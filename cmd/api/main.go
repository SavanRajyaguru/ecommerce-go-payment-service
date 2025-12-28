package main

import (
	"log"
	"net"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/api"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/api/v1/payment"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/config"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/internal/database"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/internal/event"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/internal/razorpay"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/pkg/logger"
	pb "github.com/SavanRajyaguru/ecommerce-go-payment-service/proto/payment"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/repository"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/services"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/webhook"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 1. Initialize Logger
	logger.InitLogger()

	// 2. Load Config
	config.LoadConfig()

	// 3. Connect to Database
	database.ConnectDB()

	// 4. Initialize Kafka Producer
	event.InitProducer()
	defer event.CloseProducer()

	// 5. Initialize Clients
	rzClient := razorpay.NewClient()
	// Order Client would be initialized here if we had it

	// 6. Initialize Repository & Service
	paymentRepo := repository.NewPaymentRepository()
	paymentService := services.NewPaymentService(paymentRepo, rzClient)

	// 7. Initialize Handlers
	paymentHandler := payment.NewHandler(paymentService)
	webhookHandler := webhook.NewWebhookHandler(paymentService)

	// 8. Start gRPC Server
	go func() {
		lis, err := net.Listen("tcp", ":"+config.AppConfig.GrpcPort)
		if err != nil {
			log.Fatalf("Failed to listen for gRPC: %v", err)
		}
		s := grpc.NewServer()
		pb.RegisterPaymentServiceServer(s, paymentHandler)
		reflection.Register(s)
		log.Printf("gRPC server listening at %v", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// 9. Start HTTP Server
	r := api.SetupRouter(paymentHandler, webhookHandler)
	port := config.AppConfig.AppPort
	log.Printf("HTTP server listening on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
