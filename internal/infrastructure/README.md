# infrastructure/

Адаптеры к внешнему миру. Реализует интерфейсы из domain.

## Структура

```
infrastructure/
  repository/postgres/   -- репозитории (работа с PostgreSQL)
    posts/
    comments/
    pages/
  clients/               -- клиенты к внешним сервисам
    grpc/userclient/     -- gRPC клиент
    http/externalapi/    -- REST клиент
```

## repository/

Реализация `RepositoryInterface` из domain. Каждая сущность в своей директории. Подробнее: `repository/README.md`.

## clients/

Клиенты для обращения к внешним сервисам. Подробнее: `clients/README.md`.

## Обработка ошибок

- Ошибки оборачиваются через `errlib` (например `errlib.NewNotFoundError(err)`)
- Или через `fmt.Errorf` с указанием метода: `fmt.Errorf("posts.Repository.Create: %w", err)`
- Если ошибка уже обёрнута через `errlib` в нижестоящем слое, передаётся как есть
