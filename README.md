# Go Service Template

Шаблон Go-сервиса на основе Clean Architecture + DDD. Пример реализации -- блог-сервис (посты, комментарии, страницы).

## Архитектура

![Clean Architecture](internal/domain/img.png)

Симбиоз Clean Architecture и DDD, адаптированный под Go микросервисы.

Серебряной пули не существует -- поэтому сделаны осознанные допущения в пользу удобства и простоты. Нет смысла следовать архитектурным правилам ради самих правил, если это создаёт постоянные неудобства. Go -- простой и лаконичный язык, архитектура должна это отражать.

**Основные допущения:**
- Интерфейсы живут в domain (DDD), а не на стороне потребителя (чистый Clean Arch) -- открыв domain сразу видно всю суть проекта
- Entity содержат `db` и `json` теги -- нет смысла городить отдельные db-модели с маппингом ради чистоты, если структура таблицы совпадает с доменной моделью
- DTO используются на всех слоях -- один `dto.CreatePostRequest` от handler до service без лишних маппингов
- Каждый сервис получает `MainRepository` -- доступ к транзакциям и другим репозиториям при необходимости

Слои зависимости: `transport -> service -> domain <- infrastructure`

- **domain** (Entities) -- сущности, DTO и интерфейсы. Ядро, не зависит ни от чего
- **service** (Use Cases) -- бизнес-логика, зависит только от domain
- **infrastructure** -- адаптеры (PostgreSQL, HTTP/gRPC клиенты), реализует интерфейсы из domain
- **transport** (Delivery) -- точки входа (HTTP, gRPC, Kafka), вызывает service

## Требования

- Go 1.22+
- PostgreSQL
- Kafka (опционально)
- protoc + protoc-gen-go + protoc-gen-go-grpc (для gRPC)
- swag (для Swagger)
- golangci-lint

## Быстрый старт

```bash
# 1. Настроить переменные окружения
cp .env.example .env

# 2. Запустить PostgreSQL (например через docker)
docker run -d --name blog-postgres -p 5432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=blog postgres:16

# 3. Запустить сервис
make run
```

Сервис запустится на:
- HTTP: http://localhost:8080
- gRPC: localhost:9090
- Swagger UI: http://localhost:8080/swagger/index.html

## Makefile

```bash
make run              # запуск сервиса
make build            # сборка бинарника
make test             # запуск тестов
make lint             # запуск линтера
make swagger          # генерация swagger документации
make proto            # генерация Go-кода из proto файлов
```

## Структура проекта

```
cmd/blog/
  main.go                -- точка входа, список boot-вызовов
  boot/                  -- инициализация компонентов (БД, логгер, миграции, HTTP клиент)
    httphooks/           -- хуки для HTTP клиента (логирование, трейсинг)
config/                  -- конфигурация из .env через cfgutil
internal/
  domain/                -- ядро бизнес-логики
    entity/              -- сущности (Post, Comment, Page, User)
    dto/                 -- DTO запросов и ответов (по файлу на операцию)
    *_service.go         -- интерфейсы сервисов
    *_repository.go      -- интерфейсы репозиториев
    *_client.go          -- интерфейсы внешних клиентов
  service/               -- реализация бизнес-логики (по файлу на метод)
  infrastructure/
    repository/postgres/ -- реализация репозиториев (sqlx + PostgreSQL)
    clients/             -- клиенты к внешним сервисам (gRPC, HTTP)
  transport/
    http/                -- HTTP сервер, хендлеры, middleware, роуты, swagger
    grpc/                -- gRPC сервер и хендлеры
    kafka/               -- Kafka consumer
migrations/              -- SQL миграции (goose, embed)
proto/                   -- proto файлы для gRPC
gen/                     -- сгенерированный код (proto)
docs/                    -- сгенерированная swagger документация
pkg/                     -- переиспользуемые утилиты
```

## API

### HTTP эндпоинты

| Метод  | Путь                              | Описание                    | Auth |
|--------|-----------------------------------|-----------------------------|------|
| GET    | /health/live                      | Health check                | -    |
| GET    | /health/ready                     | Readiness check             | -    |
| GET    | /swagger/*                        | Swagger UI                  | -    |
| GET    | /api/v1/posts                     | Список постов               | -    |
| GET    | /api/v1/posts/{id}                | Пост по ID                  | -    |
| POST   | /api/v1/posts                     | Создание поста              | +    |
| PUT    | /api/v1/posts/{id}                | Обновление поста            | +    |
| DELETE | /api/v1/posts/{id}                | Удаление поста              | +    |
| GET    | /api/v1/posts/{postID}/comments   | Комментарии к посту         | -    |
| POST   | /api/v1/posts/{postID}/comments   | Создание комментария        | -    |
| DELETE | /api/v1/comments/{id}             | Удаление комментария        | +    |
| GET    | /api/v1/pages                     | Список страниц              | +    |
| POST   | /api/v1/pages                     | Создание страницы           | +    |
| GET    | /api/v1/pages/{id}                | Страница по ID              | +    |
| PUT    | /api/v1/pages/{id}                | Обновление страницы         | +    |

### gRPC сервисы

- `BlogService.GetPost` -- получение поста
- `BlogService.ListPosts` -- список постов
- `BlogService.CreatePost` -- создание поста

## Создание нового сервиса на основе шаблона

1. Скопировать шаблон, заменить `blog` на имя сервиса
2. Описать сущности в `internal/domain/entity/`
3. Описать DTO в `internal/domain/dto/`
4. Определить интерфейсы в `internal/domain/`
5. Реализовать репозиторий в `internal/infrastructure/repository/postgres/`
6. Реализовать сервис в `internal/service/`
7. Добавить handler в `internal/transport/http/handlers/`
8. Зарегистрировать маршруты в `internal/transport/http/routes.go`
9. Подключить в `cmd/<name>/main.go` и `cmd/<name>/boot/`
10. Написать миграции в `migrations/`

## Основные зависимости (pkg/)

Бойлерплейт-утилиты, которые можно вынести в отдельный репозиторий (go-libs):

- **httpserverwrapper** -- обёртка над chi с Context-based хендлерами
- **grpcserverwrapper** -- обёртка над gRPC с interceptors (recovery, logging, tracing)
- **httpclientwrapper** -- HTTP клиент с before/after хуками
- **kafkautil** -- Kafka consumer с роутингом по типу события
- **safeutil** -- graceful shutdown через errgroup
- **cfgutil** -- загрузка конфигурации из .env через viper
- **errlib** -- структурированные ошибки с HTTP-кодами
- **colorutil** -- цветной вывод в терминал
- **traceutil** -- OpenTelemetry утилиты
