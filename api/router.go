package api

import (
	"time"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/api/v1/payment"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/webhook"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(paymentHandler *payment.Handler, webhookHandler *webhook.WebhookHandler) *gin.Engine {
	r := gin.Default()

	// CORS Setup
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Razorpay-Signature"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	v1 := r.Group("/v1")
	{
		paymentRoutes := v1.Group("/payments")
		{
			paymentRoutes.GET("/:id", paymentHandler.GetPaymentByID)
			paymentRoutes.POST("/webhook", webhookHandler.HandleRazorpayWebhook)
		}
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
