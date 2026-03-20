package pages

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

func (s *Service) Update(ctx context.Context, req dto.UpdatePageRequest) (*entity.Page, error) {
	page, err := s.repo.Pages().GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("pages.Service.Update: %w", err)
	}

	page.Title = req.Title
	page.Slug = generateSlug(req.Title)
	page.Content = req.Content
	page.IsPublished = req.IsPublished
	page.UpdatedAt = time.Now()

	err = s.repo.Pages().Update(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("pages.Service.Update: %w", err)
	}

	return page, nil
}
