# repository/

Реализация репозиториев через sqlx + PostgreSQL.

## Структура каждого репозитория

```
repository/postgres/posts/
  repository.go    -- структура + конструктор
  create.go        -- метод Create
  get_by_id.go     -- метод GetByID
  list.go          -- метод List
  update.go        -- метод Update
  delete.go        -- метод Delete
```

Каждый метод в отдельном файле. Имя файла совпадает с именем метода в snake_case.

## repository.go

Содержит только структуру и конструктор:

```go
type Repository struct {
    db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
    return &Repository{db: db}
}
```

## Метод в отдельном файле

```go
// create.go
func (r *Repository) Create(ctx context.Context, post *posts.Post) error {
    query := `INSERT INTO posts (title, slug, content)
        VALUES ($1, $2, $3)
        RETURNING id`

    err := r.db.QueryRowContext(ctx, query,
        post.Title, post.Slug, post.Content,
    ).Scan(&post.ID)
    if err != nil {
        return fmt.Errorf("posts.Repository.Create: %w", err)
    }

    return nil
}
```

## Добавление нового репозитория

1. Создать директорию `repository/postgres/<entity>/`
2. Создать `repository.go` со структурой и конструктором
3. Создать файл на каждый метод интерфейса
4. Подключить в `app/blog/run.go`

## Правила

- Плейсхолдеры PostgreSQL: `$1`, `$2`, `$3`
- `RETURNING id` для получения ID после INSERT
- `QueryRowContext` для одной записи, `SelectContext` для списка
- Всегда передавать `ctx` в запросы
