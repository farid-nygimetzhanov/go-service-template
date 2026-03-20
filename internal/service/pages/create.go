package pages

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

func (s *Service) Create(ctx context.Context, req dto.CreatePageRequest) (*entity.Page, error) {
	now := time.Now()

	page := &entity.Page{
		Title:       req.Title,
		Slug:        generateSlug(req.Title),
		Content:     req.Content,
		IsPublished: false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err := s.repo.Pages().Create(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("pages.Service.Create: %w", err)
	}

	return page, nil
}
