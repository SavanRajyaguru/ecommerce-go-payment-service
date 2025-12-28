package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/internal/event"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/internal/razorpay"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/models"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/repository"
)

type PaymentService struct {
	repo           repository.PaymentRepository
	razorpayClient *razorpay.Client
}

func NewPaymentService(repo repository.PaymentRepository, rz *razorpay.Client) *PaymentService {
	return &PaymentService{
		repo:           repo,
		razorpayClient: rz,
	}
}

// InitiatePayment creates a local record and calls Razorpay to create an order
func (s *PaymentService) InitiatePayment(orderID, userID string, amount float64, currency string) (*models.Payment, error) {
	// 1. Check if payment already exists for this order
	existing, _ := s.repo.GetByOrderID(orderID)
	if existing != nil {
		if existing.Status == models.PaymentStatusSuccess {
			return existing, fmt.Errorf("payment already successful for order %s", orderID)
		}
		// If failed or initiated, we might allow retry or return existing
		// For simplicity, return existing if initiated
		if existing.Status == models.PaymentStatusInitiated {
			return existing, nil
		}
	}

	// 2. Create Razorpay Order
	// Note: Razorpay "receipt" can be our OrderID
	razorpayOrderID, err := s.razorpayClient.CreateOrder(amount, currency, orderID)
	if err != nil {
		return nil, err
	}

	// 3. Save to DB
	payment := &models.Payment{
		OrderID:         orderID,
		UserID:          userID,
		Amount:          amount,
		Currency:        currency,
		RazorpayOrderID: razorpayOrderID,
		Status:          models.PaymentStatusInitiated,
	}

	err = s.repo.Create(payment)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// VerifyPayment handles the webhook callback or manual verification
// It verifies signature, updates DB, and publishes event
func (s *PaymentService) VerifyPayment(razorpayOrderID, razorpayPaymentID, signature string) error {
	// 1. Get Payment by RazorpayOrderID
	payment, err := s.repo.GetByRazorpayOrderID(razorpayOrderID)
	if err != nil {
		return fmt.Errorf("payment not found for razorpay_order_id: %s", razorpayOrderID)
	}

	// Idempotency: If already success, return
	if payment.Status == models.PaymentStatusSuccess {
		log.Printf("Payment %d already verified", payment.ID)
		return nil
	}

	// 2. Verify Signature
	if signature != "WEBHOOK_VERIFIED" {
		err = s.razorpayClient.VerifyPaymentSignature(razorpayOrderID, razorpayPaymentID, signature)
		if err != nil {
			// Mark as Failed? Or just Log? If signature fails, it might be a spoof attempt.
			// We shouldn't necessarily fail the payment record unless we are sure.
			return fmt.Errorf("signature verification failed: %v", err)
		}
	}

	// 3. Update Status
	err = s.repo.UpdateRazorpayDetails(payment.ID, razorpayOrderID, razorpayPaymentID)
	if err != nil {
		log.Printf("Failed to update details: %v", err)
	}

	err = s.repo.UpdateStatus(payment.ID, models.PaymentStatusSuccess)
	if err != nil {
		return fmt.Errorf("failed to update payment status: %v", err)
	}

	// 4. Publish Event
	if event.GlobalProducer != nil {
		ev := event.PaymentEvent{
			OrderID:   payment.OrderID,
			PaymentID: fmt.Sprintf("%d", payment.ID),
			Status:    string(models.PaymentStatusSuccess),
			Timestamp: time.Now(),
		}
		// Use background context for async publishing or pass context
		go event.GlobalProducer.PublishPaymentEvent(context.Background(), "payment.success", ev)
	}

	return nil
}

func (s *PaymentService) GetPaymentByID(id uint) (*models.Payment, error) {
	return s.repo.GetByID(id)
}
