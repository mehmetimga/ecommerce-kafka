package kafka

import (
	"encoding/json"
	"log"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/ecommerce/stock-service/config"
	"github.com/ecommerce/stock-service/services"
)

type Consumer struct {
	consumer     *kafka.Consumer
	stockService *services.StockService
	running      bool
}

func NewConsumer(cfg *config.Config, stockService *services.StockService) (*Consumer, error) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": cfg.KafkaBrokers,
		"group.id":          cfg.KafkaGroupID,
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		return nil, err
	}

	// Subscribe to order events topic
	topics := []string{"order-events"}
	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		c.Close()
		return nil, err
	}

	return &Consumer{
		consumer:     c,
		stockService: stockService,
		running:      false,
	}, nil
}

func (c *Consumer) Start() {
	c.running = true
	log.Println("Stock Service Kafka consumer started")

	for c.running {
		msg, err := c.consumer.ReadMessage(-1)
		if err != nil {
			log.Printf("Consumer error: %v", err)
			continue
		}

		c.handleMessage(msg)
	}
}

func (c *Consumer) Stop() {
	c.running = false
	c.consumer.Close()
	log.Println("Stock Service Kafka consumer stopped")
}

func (c *Consumer) handleMessage(msg *kafka.Message) {
	var event map[string]interface{}
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		log.Printf("Failed to unmarshal message: %v", err)
		return
	}

	eventType, ok := event["event_type"].(string)
	if !ok {
		log.Printf("Missing event_type in message")
		return
	}

	log.Printf("Processing event: %s", eventType)

	var err error
	switch eventType {
	case "order_created":
		err = c.stockService.HandleOrderCreated(event)
	case "order_cancelled":
		err = c.stockService.HandleOrderCancelled(event)
	case "order_completed":
		err = c.stockService.HandleOrderCompleted(event)
	default:
		log.Printf("Unknown event type: %s", eventType)
		return
	}

	if err != nil {
		log.Printf("Failed to handle %s event: %v", eventType, err)
		// In production, you might want to send to DLQ or retry
	}
}