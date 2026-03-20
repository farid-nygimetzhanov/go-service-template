package comments

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/dto"
)

func (s *Service) ListByPostID(ctx context.Context, req dto.ListCommentsRequest) (*dto.ListCommentsResponse, error) {
	comments, total, err := s.repo.Comments().ListByPostID(ctx, req.PostID, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("comments.Service.ListByPostID: %w", err)
	}

	return &dto.ListCommentsResponse{
		Comments: comments,
		Total:    total,
	}, nil
}
