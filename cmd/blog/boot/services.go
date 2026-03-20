package boot

import (
	"go-service-template/internal/domain"
	commentsSvc "go-service-template/internal/service/comments"
	pagesSvc "go-service-template/internal/service/pages"
	postsSvc "go-service-template/internal/service/posts"
)

// Services содержит все сервисы приложения
type Services struct {
	Posts    domain.PostServiceInterface
	Comments domain.CommentServiceInterface
	Pages    domain.PageServiceInterface
}

// InitServices создаёт все сервисы приложения
func InitServices(repo domain.MainRepositoryInterface, userClient domain.UserClientInterface) *Services {
	return &Services{
		Posts:    postsSvc.NewService(repo, userClient),
		Comments: commentsSvc.NewService(repo),
		Pages:    pagesSvc.NewService(repo),
	}
}
