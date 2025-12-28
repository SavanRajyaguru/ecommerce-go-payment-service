package razorpay

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/config"
	"github.com/razorpay/razorpay-go"
)

type Client struct {
	client *razorpay.Client
}

func NewClient() *Client {
	keyID := config.AppConfig.RazorpayKeyID
	keySecret := config.AppConfig.RazorpayKeySecret

	if keyID == "" || keySecret == "" {
		log.Println("Razorpay credentials not set")
		return &Client{}
	}

	client := razorpay.NewClient(keyID, keySecret)
	return &Client{client: client}
}

func (c *Client) CreateOrder(amount float64, currency, receiptID string) (string, error) {
	// Razorpay expects amount in paisa/cents (integer)
	amountInPaisa := int(amount * 100)

	data := map[string]interface{}{
		"amount":   amountInPaisa,
		"currency": currency,
		"receipt":  receiptID,
	}

	body, err := c.client.Order.Create(data, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create razorpay order: %v", err)
	}

	orderID, ok := body["id"].(string)
	if !ok {
		return "", errors.New("failed to parse razorpay order id")
	}

	return orderID, nil
}

func (c *Client) VerifyPaymentSignature(orderID, paymentID, signature string) error {
	secret := config.AppConfig.RazorpayKeySecret

	// Signature verification: HMAC_SHA256(order_id + "|" + payment_id, secret) == signature
	data := orderID + "|" + paymentID

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	if expectedSignature != signature {
		return errors.New("signature verification failed")
	}

	return nil
}
