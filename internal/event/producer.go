package event

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/config"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

type PaymentEvent struct {
	OrderID   string    `json:"order_id"`
	PaymentID string    `json:"payment_id"` // Transaction ID (Internal ID)
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

var GlobalProducer *Producer

func InitProducer() {
	brokers := config.AppConfig.Kafka.Brokers
	if len(brokers) == 0 {
		log.Println("No Kafka brokers configured, skipping producer initialization")
		return
	}

	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Balancer: &kafka.LeastBytes{},
	}
	GlobalProducer = &Producer{writer: w}
	log.Println("Kafka producer initialized")
}

func (p *Producer) PublishPaymentEvent(ctx context.Context, topic string, event PaymentEvent) error {
	if p == nil || p.writer == nil {
		return fmt.Errorf("kafka producer not initialized")
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %v", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.OrderID), // Use OrderID as key for ordering
		Value: eventBytes,
	})
	if err != nil {
		log.Printf("Failed to produce message to topic %s: %v", topic, err)
		return err
	}

	log.Printf("Published payment event to topic %s: %+v", topic, event)
	return nil
}

func CloseProducer() {
	if GlobalProducer != nil && GlobalProducer.writer != nil {
		GlobalProducer.writer.Close()
	}
}
