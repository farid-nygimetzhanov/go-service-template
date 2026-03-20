package comments

import (
	"context"
	"fmt"
)

func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repo.Comments().Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("comments.Service.Delete: %w", err)
	}

	return nil
}
