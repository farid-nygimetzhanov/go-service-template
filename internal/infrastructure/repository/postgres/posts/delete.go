package posts

import (
	"context"
	"fmt"
)

// Delete удаляет пост по ID
func (r *Repository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM posts WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("posts.Repository.Delete: %w", err)
	}

	return nil
}
