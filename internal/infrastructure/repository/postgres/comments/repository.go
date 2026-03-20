package comments

import "github.com/jmoiron/sqlx"

// Repository реализует domain.CommentRepository через sqlx
type Repository struct {
	db *sqlx.DB
}

// NewRepository создаёт репозиторий комментариев
func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}
