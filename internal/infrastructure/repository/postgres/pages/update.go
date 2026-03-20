package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// Update обновляет существующую страницу
func (r *Repository) Update(ctx context.Context, page *entity.Page) error {
	query := `UPDATE pages SET title = $1, slug = $2, content = $3, is_published = $4, updated_at = $5 WHERE id = $6`

	_, err := r.db.ExecContext(ctx, query, page.Title, page.Slug, page.Content, page.IsPublished, page.UpdatedAt, page.ID)
	if err != nil {
		return fmt.Errorf("pages.Repository.Update: %w", err)
	}

	return nil
}
