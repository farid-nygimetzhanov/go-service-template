package posts

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

func (s *Service) Update(ctx context.Context, req dto.UpdatePostRequest) (*entity.Post, error) {
	post, err := s.repo.Posts().GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("posts.Service.Update: %w", err)
	}

	post.Title = req.Title
	post.Slug = generateSlug(req.Title)
	post.Content = req.Content
	post.Status = req.Status
	post.UpdatedAt = time.Now()

	err = s.repo.Posts().Update(ctx, post)
	if err != nil {
		return nil, fmt.Errorf("posts.Service.Update: %w", err)
	}

	return post, nil
}
