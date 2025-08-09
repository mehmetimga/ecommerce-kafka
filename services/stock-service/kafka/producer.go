package kafka

import (
	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/ecommerce/stock-service/config"
)

type Producer struct {
	producer *kafka.Producer
}

func NewProducer(cfg *config.Config) (*Producer, error) {
	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": cfg.KafkaBrokers,
		"client.id":         "stock-service-producer",
		"acks":              "all",
	})
	if err != nil {
		return nil, err
	}

	return &Producer{producer: p}, nil
}

func (p *Producer) Produce(topic string, message string) error {
	return p.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value:          []byte(message),
	}, nil)
}

func (p *Producer) Close() {
	p.producer.Flush(15 * 1000)
	p.producer.Close()
}