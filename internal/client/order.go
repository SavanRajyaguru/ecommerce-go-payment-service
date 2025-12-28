package client

import (
	"log"
)

type OrderClient struct {
	// client pb.OrderServiceClient
}

func NewOrderClient(url string) *OrderClient {
	// conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()))
	// ...
	log.Println("WARNING: Order Client stub init (Proto not found)")
	return &OrderClient{}
}

// Stub methods...
