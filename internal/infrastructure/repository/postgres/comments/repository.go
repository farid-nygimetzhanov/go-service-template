package comments

import postgres "go-service-template/internal/infrastructure/repository/postgres"

// Repository реализует domain.CommentRepository через sqlx
type Repository struct {
	db postgres.Querier
}

// NewRepository создаёт репозиторий комментариев
func NewRepository(db postgres.Querier) *Repository {
	return &Repository{db: db}
}
