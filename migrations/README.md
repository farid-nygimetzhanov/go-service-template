# migrations/

SQL миграции для PostgreSQL через [goose](https://github.com/pressly/goose).

## Как работает

Миграции встроены в бинарник через `embed.FS` и выполняются автоматически при старте приложения (`boot.RunMigrations`).

```go
//go:embed *.sql
var EmbeddedMigrations embed.FS
```

## Именование файлов

Формат: `<номер>_<описание>.sql`

```
00001_create_posts.sql
00002_create_comments.sql
00003_create_pages.sql
```

Номер -- пятизначный, с ведущими нулями. Описание в snake_case.

## Формат миграции

```sql
-- +goose Up
CREATE TABLE posts (
    id         BIGSERIAL PRIMARY KEY,
    title      VARCHAR(255) NOT NULL,
    slug       VARCHAR(255) NOT NULL UNIQUE,
    content    TEXT NOT NULL,
    author_id  BIGINT NOT NULL,
    status     VARCHAR(50) DEFAULT 'draft',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS posts;
```

Обязательно указывать `-- +goose Up` и `-- +goose Down`.

## Добавление новой миграции

1. Создать файл со следующим номером: `00004_create_orders.sql`
2. Описать `-- +goose Up` (создание) и `-- +goose Down` (откат)
3. При запуске приложения миграция применится автоматически
