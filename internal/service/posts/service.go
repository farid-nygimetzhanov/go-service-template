package posts

import (
	"regexp"
	"strings"

	"go-service-template/internal/domain"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9-]`)

type Service struct {
	repo       domain.MainRepositoryInterface
	userClient domain.UserClientInterface
}

func NewService(repo domain.MainRepositoryInterface, userClient domain.UserClientInterface) *Service {
	return &Service{
		repo:       repo,
		userClient: userClient,
	}
}

// generateSlug создаёт URL-совместимый идентификатор из заголовка
func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = nonAlphanumeric.ReplaceAllString(slug, "")
	slug = strings.Trim(slug, "-")

	return slug
}
