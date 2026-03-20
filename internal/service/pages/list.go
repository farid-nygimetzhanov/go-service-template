package pages

import (
	"context"
	"fmt"

	"go-service-template/internal/domain/dto"
)

func (s *Service) List(ctx context.Context, req dto.ListPagesRequest) (*dto.ListPagesResponse, error) {
	pages, total, err := s.repo.Pages().List(ctx, req.Limit, req.Offset)
	if err != nil {
		return nil, fmt.Errorf("pages.Service.List: %w", err)
	}

	return &dto.ListPagesResponse{
		Pages: pages,
		Total: total,
	}, nil
}
