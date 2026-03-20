package comments

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// Create вставляет новый комментарий и заполняет ID через RETURNING
func (r *Repository) Create(ctx context.Context, comment *entity.Comment) error {
	query := `INSERT INTO comments (post_id, author_name, content, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	err := r.db.QueryRowContext(ctx, query,
		comment.PostID, comment.AuthorName, comment.Content, comment.CreatedAt,
	).Scan(&comment.ID)
	if err != nil {
		return fmt.Errorf("comments.Repository.Create: %w", err)
	}

	return nil
}
