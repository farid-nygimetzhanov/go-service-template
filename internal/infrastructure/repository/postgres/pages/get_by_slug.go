package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// GetBySlug возвращает страницу по уникальному slug
func (r *Repository) GetBySlug(ctx context.Context, slug string) (*entity.Page, error) {
	var page entity.Page

	query := `SELECT id, title, slug, content, is_published, created_at, updated_at FROM pages WHERE slug = $1`

	err := r.db.GetContext(ctx, &page, query, slug)
	if err != nil {
		return nil, fmt.Errorf("pages.Repository.GetBySlug: %w", err)
	}

	return &page, nil
}
