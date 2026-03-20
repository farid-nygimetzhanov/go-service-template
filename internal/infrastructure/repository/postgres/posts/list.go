package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// List возвращает список постов с пагинацией и общим количеством
func (r *Repository) List(ctx context.Context, limit, offset int) ([]entity.Post, int, error) {
	var total int

	err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM posts`)
	if err != nil {
		return nil, 0, fmt.Errorf("posts.Repository.List count: %w", err)
	}

	var list []entity.Post

	query := `SELECT id, title, slug, content, author_id, status, created_at, updated_at
		FROM posts ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	err = r.db.SelectContext(ctx, &list, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("posts.Repository.List: %w", err)
	}

	return list, total, nil
}
