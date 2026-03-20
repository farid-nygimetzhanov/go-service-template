package boot

import (
	"go-service-template/config"
	kafkaTransport "go-service-template/internal/transport/kafka"
	kafkaHandler "go-service-template/internal/transport/kafka/handler"
	"go-service-template/pkg/kafkautil"
)

// InitKafkaConsumer создаёт Kafka consumer с обработчиками событий
func InitKafkaConsumer(cfg config.KafkaConfig) *kafkautil.Consumer {
	eventHandler := kafkaHandler.NewEventHandler()

	return kafkaTransport.NewConsumer(&kafkautil.ConsumerConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.Topic,
		GroupID:        cfg.GroupID,
		MinBytes:       cfg.MinBytes,
		MaxBytes:       cfg.MaxBytes,
		MaxWait:        cfg.MaxWait,
		CommitInterval: cfg.CommitInterval,
	}, eventHandler)
}
