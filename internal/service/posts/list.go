package posts

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/dto"
)

func (s *Service) List(ctx context.Context, req dto.ListPostsRequest) (*dto.ListPostsResponse, error) {
	posts, total, err := s.repo.Posts().List(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("posts.Service.List: %w", err)
	}

	return &dto.ListPostsResponse{
		Posts: posts,
		Total: total,
	}, nil
}
