package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// Create вставляет новую страницу и заполняет ID через RETURNING
func (r *Repository) Create(ctx context.Context, page *entity.Page) error {
	query := `INSERT INTO pages (title, slug, content, is_published, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err := r.db.QueryRowContext(ctx, query,
		page.Title, page.Slug, page.Content, page.IsPublished, page.CreatedAt, page.UpdatedAt,
	).Scan(&page.ID)
	if err != nil {
		return fmt.Errorf("pages.Repository.Create: %w", err)
	}

	return nil
}
