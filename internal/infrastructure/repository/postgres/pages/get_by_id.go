package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// GetByID возвращает страницу по первичному ключу
func (r *Repository) GetByID(ctx context.Context, id int64) (*entity.Page, error) {
	var page entity.Page

	query := `SELECT id, title, slug, content, is_published, created_at, updated_at FROM pages WHERE id = $1`

	err := r.db.GetContext(ctx, &page, query, id)
	if err != nil {
		return nil, fmt.Errorf("pages.Repository.GetByID: %w", err)
	}

	return &page, nil
}
