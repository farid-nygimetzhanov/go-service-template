package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// GetByID возвращает пост по первичному ключу
func (r *Repository) GetByID(ctx context.Context, id int64) (*entity.Post, error) {
	var post entity.Post

	query := `SELECT id, title, slug, content, author_id, status, created_at, updated_at FROM posts WHERE id = $1`

	err := r.db.GetContext(ctx, &post, query, id)
	if err != nil {
		return nil, fmt.Errorf("posts.Repository.GetByID: %w", err)
	}

	return &post, nil
}
