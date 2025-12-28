package payment

import (
	"context"
	"net/http"
	"strconv"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/pkg/utils"
	pb "github.com/SavanRajyaguru/ecommerce-go-payment-service/proto/payment"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/services"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *services.PaymentService
	pb.UnimplementedPaymentServiceServer
}

func NewHandler(service *services.PaymentService) *Handler {
	return &Handler{service: service}
}

// HTTP Handler: Get Payment By ID
func (h *Handler) GetPaymentByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, "Invalid payment ID", err.Error())
		return
	}

	payment, err := h.service.GetPaymentByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, "Failed to fetch payment", err.Error())
		return
	}
	if payment == nil {
		utils.SendError(c, http.StatusNotFound, "Payment not found", "")
		return
	}

	utils.SendSuccess(c, payment, "Payment details retrieved")
}

// gRPC Handler: InitiatePayment
func (h *Handler) InitiatePayment(ctx context.Context, req *pb.InitiatePaymentRequest) (*pb.InitiatePaymentResponse, error) {
	// Assuming req.Amount is already double, but if it needs conversion handle it.
	// Models might use float64.

	// We need currency. As per proto, it's not passed, assuming default INR or we should update proto.
	// For now, I'll default to INR.

	payment, err := h.service.InitiatePayment(req.OrderId, req.UserId, req.Amount, "INR")
	if err != nil {
		return &pb.InitiatePaymentResponse{
			Status: "FAILED",
		}, err // Or return error properly
	}

	return &pb.InitiatePaymentResponse{
		TransactionId:   payment.RazorpayPaymentID, // Or internal ID? Usually local ID or Order ID
		Status:          string(payment.Status),
		RazorpayOrderId: payment.RazorpayOrderID,
	}, nil
}
