package comments

import "go-service-template/internal/domain"

type Service struct {
	repo domain.MainRepositoryInterface
}

func NewService(repo domain.MainRepositoryInterface) *Service {
	return &Service{repo: repo}
}
