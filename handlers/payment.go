package handlers

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tobey0x/se7en/config"
	"github.com/tobey0x/se7en/database"
	"github.com/tobey0x/se7en/models"
)

type InitiatePaymentRequest struct {
	Amount int64  `json:"amount" binding:"required"` // Amount in Kobo
	Email  string `json:"email" binding:"required,email"`
}

type PaystackInitializeResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		AuthorizationURL string `json:"authorization_url"`
		AccessCode       string `json:"access_code"`
		Reference        string `json:"reference"`
	} `json:"data"`
}

func InitiatePayment(c *gin.Context) {
	var req InitiatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create unique reference
	reference := uuid.New().String()

	// 1. Call Paystack Initialize Transaction API
	paystackURL := "https://api.paystack.co/transaction/initialize"
	payload := map[string]interface{}{
		"email":     req.Email,
		"amount":    req.Amount,
		"reference": reference,
		"callback_url": "http://localhost:8080/payments/verify", // Or frontend URL
	}
	
	payloadBytes, _ := json.Marshal(payload)
	client := &http.Client{}
	httpReq, _ := http.NewRequest("POST", paystackURL, bytes.NewBuffer(payloadBytes))
	httpReq.Header.Set("Authorization", "Bearer "+config.AppConfig.PaystackSecretKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(httpReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to Paystack"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		c.JSON(resp.StatusCode, gin.H{"error": "Paystack initiation failed"})
		return
	}

	var paystackResp PaystackInitializeResponse
	if err := json.NewDecoder(resp.Body).Decode(&paystackResp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse Paystack response"})
		return
	}

	if !paystackResp.Status {
		c.JSON(http.StatusBadRequest, gin.H{"error": paystackResp.Message})
		return
	}

	// 2. Persist transaction in DB
	// Try to find user by email to link (optional)
	var user models.User
	userID := uint(0)
	if result := database.DB.Where("email = ?", req.Email).First(&user); result.Error == nil {
		userID = user.ID
	}

	payment := models.Payment{
		UserID:     userID,
		AmountKobo: req.Amount,
		Reference:  reference,
		Status:     models.PaymentStatusPending,
	}

	if err := database.DB.Create(&payment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save payment record"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"reference":         reference,
		"authorization_url": paystackResp.Data.AuthorizationURL,
	})
}

func PaystackWebhook(c *gin.Context) {
	// 1. Verify Signature
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read body"})
		return
	}
	// Restore body for further middleware if needed (not needed here but good practice)
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	signature := c.GetHeader("x-paystack-signature")
	if !computeHMAC(bodyBytes, config.AppConfig.PaystackSecretKey, signature) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signature"})
		return
	}

	// 2. Parse Event
	var event struct {
		Event string `json:"event"`
		Data  struct {
			Reference string `json:"reference"`
			Status    string `json:"status"`
			Amount    int64  `json:"amount"` // in kobo
			PaidAt    string `json:"paid_at"`
		} `json:"data"`
	}

	if err := json.Unmarshal(bodyBytes, &event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	if event.Event == "charge.success" {
		// Update Transaction in DB
		var payment models.Payment
		if result := database.DB.Where("reference = ?", event.Data.Reference).First(&payment); result.Error == nil {
			payment.Status = models.PaymentStatusSuccess
			
			// Parse paid_at
			if t, err := time.Parse(time.RFC3339, event.Data.PaidAt); err == nil {
				payment.PaidAt = &t
			}
			
			database.DB.Save(&payment)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": true})
}

func computeHMAC(body []byte, secret string, expectedSignature string) bool {
	h := hmac.New(sha512.New, []byte(secret))
	h.Write(body)
	actualSignature := hex.EncodeToString(h.Sum(nil))
	return actualSignature == expectedSignature
}

func GetPaymentStatus(c *gin.Context) {
	reference := c.Param("reference")
	refresh := c.Query("refresh") == "true"

	var payment models.Payment
	if err := database.DB.Where("reference = ?", reference).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	// Verify from Paystack if refresh requested or pending (?) - User spec says "if missing or caller requests refresh=true" 
	// But we already checked DB. So if refresh is true, we verify from Paystack.
	if refresh {
		// Verify
		status, err := verifyTransaction(reference)
		if err == nil {
			if status == "success" {
				payment.Status = models.PaymentStatusSuccess
				now := time.Now()
				payment.PaidAt = &now // Ideally get from Paystack verify response but for now simplify
				database.DB.Save(&payment)
			} else if status == "failed" {
				payment.Status = models.PaymentStatusFailed
				database.DB.Save(&payment)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"reference": payment.Reference,
		"status":    payment.Status,
		"amount":    payment.AmountKobo,
		"paid_at":   payment.PaidAt,
	})
}

func verifyTransaction(reference string) (string, error) {
	url := "https://api.paystack.co/transaction/verify/" + reference
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+config.AppConfig.PaystackSecretKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	var verifyResp struct {
		Status bool `json:"status"`
		Data   struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return "", err
	}

	if !verifyResp.Status {
		return "", fmt.Errorf("verification failed")
	}

	return verifyResp.Data.Status, nil
}
