# domain/

Ядро бизнес-логики. Содержит сущности, DTO и интерфейсы. Не зависит ни от какого другого пакета проекта.

![Clean Architecture](img.png)

## Структура

```
domain/
  entity/              -- сущности (по файлу на сущность)
    post.go
    comment.go
    page.go
    user.go
  dto/                 -- DTO запросов/ответов (по файлу на операцию)
    create_post.go
    update_post.go
    list_posts.go
    get_post.go
    ...
  post_service.go      -- интерфейс PostService
  post_repository.go   -- интерфейс PostRepository
  comment_service.go   -- интерфейс CommentService
  comment_repository.go
  page_service.go
  page_repository.go
  user_client.go       -- интерфейс UserClient (внешний сервис)
  main_repository_interface.go  -- MainRepository (агрегатор репозиториев + транзакции)
```

## Почему интерфейсы здесь, а не у потребителя?

По чистому Clean Architecture интерфейсы определяются на стороне потребителя. Но в DDD подходе domain -- это центр вселенной, и все слои знают о нём. Открыв domain, сразу видно всю суть проекта: какие сущности, какие операции, какие контракты.

## Правила

- Никаких зависимостей от других пакетов проекта
- Сущности и DTO -- чистые структуры данных (теги `db`/`json` допустимы)
- Интерфейсы определяются здесь (DDD подход)
- Без бизнес-логики (она в service/)
