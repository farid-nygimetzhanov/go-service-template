package posts

import "github.com/jmoiron/sqlx"

// Repository реализует domain.PostRepository через sqlx
type Repository struct {
	db *sqlx.DB
}

// NewRepository создаёт репозиторий постов
func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}
