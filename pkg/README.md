# pkg/

Переиспользуемые утилитные пакеты. Могут использоваться как внутри проекта, так и в других сервисах.

## Обзор пакетов

### Серверы и клиенты

| Пакет | Назначение |
|-------|-----------|
| `httpserverwrapper` | HTTP сервер на основе chi. Context-based хендлеры, автоматический маппинг ошибок в JSON |
| `httpclientwrapper` | HTTP клиент с builder-паттерном для запросов, поддержка стримов |
| `grpcserverwrapper` | gRPC сервер с interceptors (recovery, logging, tracing, error mapping) |
| `kafkautil` | Kafka consumer с роутингом по типу события, offset tracking |

### Инфраструктура

| Пакет | Назначение |
|-------|-----------|
| `cfgutil` | Загрузка конфигурации из `.env` и переменных окружения через viper |
| `safeutil` | Graceful shutdown: управление горутинами через errgroup, перехват сигналов ОС |
| `dbutil` | Утилиты для работы с БД (distributed lock) |
| `cacheutil` | In-memory кэш |
| `loggerutil` | Настройка `slog` с кастомными атрибутами и обработчиками |

### Обработка данных

| Пакет | Назначение |
|-------|-----------|
| `errlib` | Структурированные ошибки с HTTP-кодами (`AppError`): BadRequest, NotFound, Forbidden и т.д. |
| `sanitizer` | Очистка и обрезка данных: тело запроса, query параметры, длинные лог-поля |
| `textutil` | Работа с текстом (конкатенация непустых строк) |
| `timeutil` | Утилиты для работы со временем |

### Наблюдаемость

| Пакет | Назначение |
|-------|-----------|
| `traceutil` | OpenTelemetry трейсинг, стек вызовов для логов |
| `ctxutil` | Работа с контекстом: request_id, метаданные |
| `color` | ANSI-цвета для консольного вывода |

## errlib -- основные методы

```go
errlib.NewBadRequestError("сообщение", err)    // 400
errlib.NewNotFoundError(err)                    // 404
errlib.NewUnauthorizedError(err)                // 401
errlib.NewForbiddenError(err)                   // 403
errlib.NewBusinessError("CODE", "сообщение")    // 422
errlib.NewInternalError(err)                    // 500
errlib.NewValidationError(details, err)         // 400 с деталями полей
```

## safeutil -- паттерн использования

```go
gracefully := safeutil.NewGracefullyShutdown(ctx)
gracefully.Go(server.Start)           // запуск горутины с recover
gracefully.MustClose(server.Stop)     // регистрация cleanup
gracefully.Wait()                     // блокировка до shutdown
```
