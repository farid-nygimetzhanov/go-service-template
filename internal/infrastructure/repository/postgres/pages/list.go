package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// List возвращает список страниц с пагинацией и общим количеством
func (r *Repository) List(ctx context.Context, limit, offset int) ([]entity.Page, int, error) {
	var total int

	err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM pages`)
	if err != nil {
		return nil, 0, fmt.Errorf("pages.Repository.List count: %w", err)
	}

	var list []entity.Page

	query := `SELECT id, title, slug, content, is_published, created_at, updated_at
		FROM pages ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	err = r.db.SelectContext(ctx, &list, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("pages.Repository.List: %w", err)
	}

	return list, total, nil
}
