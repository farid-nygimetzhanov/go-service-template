# boot/

Инициализация компонентов приложения. Каждый компонент в отдельном файле.

В boot стоит выносить инициализацию если она занимает более 1 строки кода. Если инициализация однострочная (например `postgres.NewMainRepo(db)`) -- вызывай напрямую в `main.go`, обёртка не нужна.

## Файлы

| Файл | Что делает |
|------|-----------|
| `config.go` | Загрузка конфигурации (singleton) |
| `logger.go` | Настраивает `slog` через `loggerutil` с инжекцией `request_id` |
| `postgres_database.go` | Подключение к PostgreSQL, настройка пула соединений |
| `migrations.go` | Запуск миграций через `goose` из `embed.FS` |
| `http_client.go` | Общий HTTP клиент с хуками логирования и трейсинга |
| `http_server.go` | HTTP сервер с middlewares и регистрацией роутов |
| `grpc_client.go` | gRPC клиент для сервиса пользователей |
| `kafka.go` | Kafka consumer с обработчиками событий |
| `services.go` | Создание всех сервисов приложения |
| `httphooks/` | Хуки для HTTP клиента (логирование, трейсинг) |

## Порядок вызова в main.go

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    gracefully := safeutil.NewGracefullyShutdown(ctx)

    boot.InitLogger()
    cfg := boot.InitConfig()
    traceutil.Configure(cfg.Environment, cfg.ServiceName)

    db := boot.InitPostgresDB(cfg.DB)
    boot.RunMigrations(db.DB)

    mainRepo := postgres.NewMainRepo(db)                                    // однострочная -- напрямую
    gracefully.MustClose(mainRepo.Close)

    mainHttpClient := boot.InitHttpClient(cfg.HttpClient)                   // многострочная -- через boot
    userAPIClient := externalapi.NewClient(mainHttpClient, cfg.Host)        // однострочная -- напрямую

    grpcUserClient := boot.InitGRPCUserClient(cfg.UserServiceGrpcClient)
    gracefully.MustClose(grpcUserClient.Close)

    services := boot.InitServices(mainRepo, userAPIClient)

    httpServer := boot.InitHTTPServer(cfg.HttpServer, services)
    gracefully.Go(httpServer.Start)
    gracefully.MustClose(httpServer.Stop)

    grpcServer := grpcTransport.NewServer(cfg.GrpcServer, services.Posts)   // однострочная -- напрямую
    gracefully.Go(grpcServer.Start)
    gracefully.MustClose(grpcServer.Stop)

    consumer := boot.InitKafkaConsumer(cfg.Kafka)
    gracefully.GoContext(consumer.Listen)
    gracefully.MustClose(consumer.Close)

    gracefully.Wait()
}
```
