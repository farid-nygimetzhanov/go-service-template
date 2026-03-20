package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

func (s *Service) GetBySlug(ctx context.Context, slug string) (*entity.Post, error) {
	post, err := s.repo.Posts().GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("posts.Service.GetBySlug: %w", err)
	}

	return post, nil
}
