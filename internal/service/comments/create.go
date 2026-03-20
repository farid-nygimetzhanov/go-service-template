package comments

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

func (s *Service) Create(ctx context.Context, req dto.CreateCommentRequest) (*entity.Comment, error) {
	comment := &entity.Comment{
		PostID:     req.PostID,
		AuthorName: req.AuthorName,
		Content:    req.Content,
		CreatedAt:  time.Now(),
	}

	err := s.repo.Comments().Create(ctx, comment)
	if err != nil {
		return nil, fmt.Errorf("comments.Service.Create: %w", err)
	}

	return comment, nil
}
