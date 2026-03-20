# service/

Слой бизнес-логики. Реализует `ServiceInterface` из domain.

## Структура

```
service/
  posts/service.go
  comments/service.go
  pages/service.go
```

Один файл `service.go` на сущность. Если сервис разрастается, можно выносить методы в отдельные файлы.

## Паттерн

```go
type Service struct {
    repo domain.RepositoryInterface
}

func NewService(repo domain.RepositoryInterface) *Service {
    return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req domain.CreateRequest) (*domain.Post, error) {
    post := &domain.Post{
        Title:     req.Title,
        CreatedAt: time.Now(),
    }

    err := s.repo.Create(ctx, post)
    if err != nil {
        return nil, fmt.Errorf("posts.Service.Create: %w", err)
    }

    return post, nil
}
```

## Обработка ошибок

- Ошибки оборачиваются через `fmt.Errorf("метод: %w", err)`
- Если нижестоящий слой (repository) уже обернул ошибку через `errlib`, возвращаем как есть (`return err`)
- Не используем `errlib` в service -- это задача transport и infrastructure

## Правила

- Зависит только от domain (интерфейсы и сущности)
- DI через конструктор `NewService(...)`
- Содержит бизнес-логику: валидация, трансформация, оркестрация вызовов
- Не знает про HTTP, gRPC, SQL
