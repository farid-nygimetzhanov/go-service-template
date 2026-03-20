package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

func (s *Service) GetByID(ctx context.Context, id int64) (*entity.Post, error) {
	post, err := s.repo.Posts().GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("posts.Service.GetByID: %w", err)
	}

	return post, nil
}
