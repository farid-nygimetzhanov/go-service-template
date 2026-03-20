package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

func (s *Service) GetBySlug(ctx context.Context, slug string) (*entity.Page, error) {
	page, err := s.repo.Pages().GetBySlug(ctx, slug)
	if err != nil {
		return nil, fmt.Errorf("pages.Service.GetBySlug: %w", err)
	}

	return page, nil
}
