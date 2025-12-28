package models

import (
	"time"

	"gorm.io/gorm"
)

type PaymentStatus string

const (
	PaymentStatusInitiated PaymentStatus = "INITIATED"
	PaymentStatusSuccess   PaymentStatus = "SUCCESS"
	PaymentStatusFailed    PaymentStatus = "FAILED"
)

type Payment struct {
	ID                uint          `gorm:"primaryKey"`
	OrderID           string        `gorm:"index;not null"`
	UserID            string        `gorm:"not null"`
	Amount            float64       `gorm:"not null"`
	Currency          string        `gorm:"default:INR"`
	RazorpayOrderID   string        `gorm:"uniqueIndex"`
	RazorpayPaymentID string        `gorm:"index"`
	Status            PaymentStatus `gorm:"type:varchar(20);default:INITIATED"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`
}
