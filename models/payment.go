package models

import (
	"time"
)

type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusSuccess PaymentStatus = "success"
	PaymentStatusFailed  PaymentStatus = "failed"
)

type Payment struct {
	ID        uint          `gorm:"primaryKey" json:"id"`
	UserID    uint          `json:"user_id"` // Optional: link to User if logged in
	Amount    float64       `json:"amount"` // Stored in Kobo/cents or major unit? Paystack uses Kobo. Let's assume Kobo (int) but float for safety or just int. Paystack is int.
	// Actually Paystack amount is in kobo (integer). Let's use int64.
	// However, request body might be JSON number.
	AmountKobo int64         `json:"amount_kobo"`
	Reference  string        `gorm:"uniqueIndex;not null" json:"reference"`
	Status     PaymentStatus `json:"status"`
	PaidAt     *time.Time    `json:"paid_at"`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}
