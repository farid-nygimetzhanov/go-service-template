package pages

import postgres "go-service-template/internal/infrastructure/repository/postgres"

// Repository реализует domain.PageRepository через sqlx
type Repository struct {
	db postgres.Querier
}

// NewRepository создаёт репозиторий страниц
func NewRepository(db postgres.Querier) *Repository {
	return &Repository{db: db}
}
