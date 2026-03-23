package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain"
)

// Delete удаляет пост вместе со всеми его комментариями в одной транзакции.
func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repo.WithTx(func(tx domain.MainRepositoryInterface) error {
		// Сначала удаляем комментарии (FK → posts)
		if err := tx.Comments().DeleteByPostID(ctx, id); err != nil {
			return fmt.Errorf("удаление комментариев: %w", err)
		}

		// Затем удаляем сам пост
		if err := tx.Posts().Delete(ctx, id); err != nil {
			return fmt.Errorf("удаление поста: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("posts.Service.Delete: %w", err)
	}

	return nil
}
