package comments

import (
	"context"
	"fmt"
)

// DeleteByPostID удаляет все комментарии поста
func (r *Repository) DeleteByPostID(ctx context.Context, postID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM comments WHERE post_id = $1`, postID)
	if err != nil {
		return fmt.Errorf("comments.Repository.DeleteByPostID: %w", err)
	}

	return nil
}
