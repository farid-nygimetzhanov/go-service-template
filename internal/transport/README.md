# transport/

Транспортный слой -- точки входа в приложение. Принимает внешние запросы и вызывает service.

## Структура

```
transport/
  http/              -- REST API (httpserverwrapper + chi)
    routes.go        -- регистрация маршрутов
    handlers/        -- обработчики запросов
    middlewares/     -- middleware (логирование, recovery, request_id)
  grpc/              -- gRPC сервер (grpcserverwrapper)
    server.go        -- создание и настройка сервера
    handlers/        -- обработчики gRPC вызовов
  kafka/             -- Kafka consumer (kafkautil)
    consumer.go      -- создание consumer с роутингом
    handler/         -- обработчики событий
```

## Правила

- Handler зависит от `ServiceInterface` из domain, а не от конкретной реализации
- Ошибки в handler оборачиваются через `errlib`
- Если service уже вернул `errlib`-ошибку, передаём как есть
- DI через конструкторы: `NewPostsHandler(service posts.ServiceInterface)`
