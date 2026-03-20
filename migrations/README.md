# migrations/

SQL миграции для PostgreSQL через [goose](https://github.com/pressly/goose).

## Как работает

Миграции встроены в бинарник через `embed.FS` и выполняются автоматически при старте приложения (`boot.RunMigrations`).

```go
//go:embed *.sql
var EmbeddedMigrations embed.FS
```

## Именование файлов

Формат goose timestamp: `YYYYMMDDHHMMSS_<описание>.sql`

```
20260101000001_create_posts.sql
20260101000002_create_comments.sql
20260101000003_create_pages.sql
```

## Формат миграции

Обязательные аннотации goose:

```sql
-- +goose Up
-- +goose StatementBegin
CREATE TABLE posts (
    id         BIGSERIAL PRIMARY KEY,
    title      VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_posts_title ON posts (title);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS posts;
-- +goose StatementEnd
```

- `-- +goose Up` / `-- +goose Down` -- направление миграции
- `-- +goose StatementBegin` / `-- +goose StatementEnd` -- границы блока SQL (обязательно если несколько statements)

## Таблица версий

Goose создаёт служебную таблицу `goose_db_version` в БД для отслеживания применённых миграций:

```
 id | version_id |         is_applied
----+------------+-----------------------------
  1 |          0 | t
  2 | 20260101000001 | t
  3 | 20260101000002 | t
```

По умолчанию таблица называется `goose_db_version`. Если в одной БД несколько сервисов, имя можно переопределить чтобы избежать конфликтов:

```go
goose.SetTableName("blog_service_migrations")
```

Вызывать до `goose.Up()` в `boot/migrations.go`.

## Добавление новой миграции

1. Создать файл с timestamp: `20260320120000_create_orders.sql`
2. Описать `-- +goose Up` и `-- +goose Down` с `StatementBegin`/`StatementEnd`
3. При запуске приложения миграция применится автоматически
