package comments

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

// ListByPostID возвращает комментарии к посту с пагинацией и общим количеством
func (r *Repository) ListByPostID(ctx context.Context, postID int64, limit, offset int) ([]entity.Comment, int, error) {
	var total int

	err := r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM comments WHERE post_id = $1`, postID)
	if err != nil {
		return nil, 0, fmt.Errorf("comments.Repository.ListByPostID count: %w", err)
	}

	var list []entity.Comment

	query := `SELECT id, post_id, author_name, content, created_at
		FROM comments WHERE post_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	err = r.db.SelectContext(ctx, &list, query, postID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("comments.Repository.ListByPostID: %w", err)
	}

	return list, total, nil
}
