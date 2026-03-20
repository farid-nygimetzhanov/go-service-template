package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/entity"
)

func (s *Service) GetByID(ctx context.Context, id int64) (*entity.Page, error) {
	page, err := s.repo.Pages().GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("pages.Service.GetByID: %w", err)
	}

	return page, nil
}
