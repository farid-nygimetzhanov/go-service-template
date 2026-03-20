package comments

import (
	"context"
	"fmt"
)

// Delete удаляет комментарий по ID
func (r *Repository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM comments WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("comments.Repository.Delete: %w", err)
	}

	return nil
}
