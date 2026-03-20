# transport/kafka/

Kafka consumer на основе `kafkautil`.

## Структура

```
kafka/
  consumer.go        -- создание consumer, настройка роутинга
  handler/
    handler.go       -- структура EventHandler + конструктор
    events.go        -- обработчики конкретных событий
```

## Роутинг по типу события

Consumer использует `SetResolver` для извлечения типа события из JSON-тела сообщения:

```go
consumer.SetupRoutes(func(c *kafkautil.Consumer) {
    // Извлекаем поле "type" из JSON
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
```

## Обработчик события

```go
func (h *EventHandler) HandlePostCreated(ctx context.Context, msg kafka.Message) error {
    var data struct {
        PostID int64  `json:"post_id"`
        Title  string `json:"title"`
    }

    err := json.Unmarshal(msg.Value, &data)
    if err != nil {
        return fmt.Errorf("handlePostCreated unmarshal: %w", err)
    }

    // бизнес-логика...
    return nil
}
```

Сигнатура обработчика: `func(ctx context.Context, msg kafka.Message) error`

## Добавление нового события

1. Добавить `c.Handle("event.type", handler.HandleEventType)` в `consumer.go`
2. Реализовать метод в `handler/events.go`

## Конфигурация

Параметры consumer задаются в `config/config.go`:
- `Brokers` -- адреса Kafka брокеров
- `Topic` -- топик для чтения
- `GroupID` -- идентификатор consumer group
- `MinBytes`, `MaxBytes` -- размер batch
- `MaxWait` -- максимальное ожидание
- `CommitInterval` -- интервал коммита offset
