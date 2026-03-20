package pages

import "github.com/jmoiron/sqlx"

// Repository реализует domain.PageRepository через sqlx
type Repository struct {
	db *sqlx.DB
}

// NewRepository создаёт репозиторий страниц
func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}
