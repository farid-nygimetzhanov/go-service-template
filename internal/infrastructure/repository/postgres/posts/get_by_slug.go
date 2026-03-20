package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// GetBySlug возвращает пост по уникальному slug
func (r *Repository) GetBySlug(ctx context.Context, slug string) (*entity.Post, error) {
	var post entity.Post

	query := `SELECT id, title, slug, content, author_id, status, created_at, updated_at FROM posts WHERE slug = $1`

	err := r.db.GetContext(ctx, &post, query, slug)
	if err != nil {
		return nil, fmt.Errorf("posts.Repository.GetBySlug: %w", err)
	}

	return &post, nil
}
