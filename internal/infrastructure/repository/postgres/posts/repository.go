package posts

import postgres "go-service-template/internal/infrastructure/repository/postgres"

// Repository реализует domain.PostRepository через sqlx
type Repository struct {
	db postgres.Querier
}

// NewRepository создаёт репозиторий постов
func NewRepository(db postgres.Querier) *Repository {
	return &Repository{db: db}
}
