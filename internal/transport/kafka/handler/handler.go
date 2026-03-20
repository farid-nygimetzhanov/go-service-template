package handler

// EventHandler обработчик событий Kafka
type EventHandler struct{}

// NewEventHandler создаёт обработчик событий
func NewEventHandler() *EventHandler {
	return &EventHandler{}
}
