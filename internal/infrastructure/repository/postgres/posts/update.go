package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// Update обновляет существующий пост
func (r *Repository) Update(ctx context.Context, post *entity.Post) error {
	query := `UPDATE posts SET title = $1, slug = $2, content = $3, status = $4, updated_at = $5 WHERE id = $6`

	_, err := r.db.ExecContext(ctx, query, post.Title, post.Slug, post.Content, post.Status, post.UpdatedAt, post.ID)
	if err != nil {
		return fmt.Errorf("posts.Repository.Update: %w", err)
	}

	return nil
}
