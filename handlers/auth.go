package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/tobey0x/se7en/config"
	"github.com/tobey0x/se7en/database"
	"github.com/tobey0x/se7en/models"
)

// GoogleUserInfo represents the data returned by Google's UserInfo API
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
}

func GetAuthGoogle(c *gin.Context) {
	// Construct Google OAuth URL
	authURL := fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid%%20email%%20profile",
		config.AppConfig.GoogleClientID,
		url.QueryEscape(config.AppConfig.GoogleRedirectURL),
	)

	// Return redirect or JSON URL
	if c.Query("json") == "true" {
		c.JSON(http.StatusOK, gin.H{"google_auth_url": authURL})
	} else {
		c.Redirect(http.StatusFound, authURL)
	}
}

func GetAuthGoogleCallback(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Code not found"})
		return
	}

	// 1. Exchange code for token
	tokenURL := "https://oauth2.googleapis.com/token"
	data := url.Values{}
	data.Set("client_id", config.AppConfig.GoogleClientID)
	data.Set("client_secret", config.AppConfig.GoogleClientSecret)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", config.AppConfig.GoogleRedirectURL)

	resp, err := http.PostForm(tokenURL, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange code for token"})
		return
	}
	defer resp.Body.Close()

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse token response"})
		return
	}

	// 2. Fetch user info
	userInfoURL := "https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + tokenResp.AccessToken
	respUser, err := http.Get(userInfoURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user info"})
		return
	}
	defer respUser.Body.Close()

	var googleUser GoogleUserInfo
	if err := json.NewDecoder(respUser.Body).Decode(&googleUser); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse user info"})
		return
	}

	// 3. Create or Update User in DB
	var user models.User
	result := database.DB.Where("email = ?", googleUser.Email).First(&user)
	
	if result.Error != nil {
		// Create new user
		user = models.User{
			Email:    googleUser.Email,
			Name:     googleUser.Name,
			GoogleID: googleUser.ID,
			Picture:  googleUser.Picture,
		}
		if err := database.DB.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
	} else {
		// Update existing user info if needed
		user.Name = googleUser.Name
		user.Picture = googleUser.Picture
		user.GoogleID = googleUser.ID // Ensure GoogleID is linked if they signed up differently before (simplification)
		database.DB.Save(&user)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Authentication successful",
		"user":    user,
	})
}
