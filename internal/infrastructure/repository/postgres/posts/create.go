package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// Create вставляет новый пост и заполняет ID через RETURNING
func (r *Repository) Create(ctx context.Context, post *entity.Post) error {
	query := `INSERT INTO posts (title, slug, content, author_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	err := r.db.QueryRowContext(ctx, query,
		post.Title, post.Slug, post.Content, post.AuthorID, post.Status, post.CreatedAt, post.UpdatedAt,
	).Scan(&post.ID)
	if err != nil {
		return fmt.Errorf("posts.Repository.Create: %w", err)
	}

	return nil
}
