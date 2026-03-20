package posts

import (
	"context"
	"fmt"
)

func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repo.Posts().Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("posts.Service.Delete: %w", err)
	}

	return nil
}
