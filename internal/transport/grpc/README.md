# transport/grpc/

gRPC сервер на основе `grpcserverwrapper`.

## Структура

```
grpc/
  server.go          -- создание сервера, регистрация сервисов
  handlers/
    posts.go         -- реализация gRPC сервиса (BlogServiceServer)
```

## server.go

```go
func NewServer(port uint, postService posts.ServiceInterface) *grpcserverwrapper.Server {
    srv := grpcserverwrapper.NewServer(port)

    // Регистрация после генерации proto:
    // blogv1.RegisterBlogServiceServer(srv.GrpcServer(), handlers.NewBlogHandler(postService))

    return srv
}
```

## Добавление нового gRPC сервиса

1. Описать proto файл в `proto/<service>/v1/<service>.proto`
2. Сгенерировать код: `make proto-generate`
3. Создать handler в `handlers/` с реализацией сгенерированного интерфейса
4. Зарегистрировать в `server.go` через `RegisterXxxServer(srv.GrpcServer(), handler)`
5. Передать зависимости (service) через `run.go`

## Interceptors

`grpcserverwrapper` включает набор interceptors из `pkg/grpcserverwrapper/interceptors/`:
- `recovery` -- перехват паник
- `logging` -- логирование вызовов
- `context` -- обогащение контекста
- `error_mapping` -- маппинг ошибок в gRPC коды
- `tracing` -- трейсинг

## Запуск и остановка

```go
gracefully.Go(grpcServer.Start)
gracefully.MustClose(grpcServer.Stop)
```
