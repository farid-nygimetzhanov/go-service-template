package kafka

import (
	"encoding/json"

	"github.com/segmentio/kafka-go"

	"go-service-template/internal/transport/kafka/handler"
	"go-service-template/pkg/kafkautil"
)

// NewConsumer создаёт Kafka consumer через kafkautil с роутингом по типу события
func NewConsumer(cfg *kafkautil.ConsumerConfig, eventHandler *handler.EventHandler) *kafkautil.Consumer {
	consumer := kafkautil.NewConsumer(*cfg)

	consumer.SetupRoutes(func(c *kafkautil.Consumer) {
		// Роутинг по полю type из JSON-тела сообщения
		c.SetResolver(func(msg kafka.Message) string {
			var event struct {
				Type string `json:"type"`
			}
			_ = json.Unmarshal(msg.Value, &event)
			return event.Type
		})

		c.Handle("post.created", eventHandler.HandlePostCreated)
		c.Handle("post.updated", eventHandler.HandlePostUpdated)
		c.Handle("comment.created", eventHandler.HandleCommentCreated)
	})

	return consumer
}
