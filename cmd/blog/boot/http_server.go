package boot

import (
	"go-service-template/config"
	httpTransport "go-service-template/internal/transport/http"
	"go-service-template/internal/transport/http/handlers"
	"go-service-template/internal/transport/http/middlewares"
	"go-service-template/pkg/httpserverwrapper"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// InitHTTPServer создаёт и настраивает HTTP сервер
func InitHTTPServer(cfg config.HttpServerConfig, svc *Services) *httpserverwrapper.Server {
	httpServer := httpserverwrapper.NewServer(cfg.Port)

	httpServer.SetupMiddlewares(
		chimiddleware.RealIP,
		middlewares.RecoveryMiddleware,
		middlewares.RequestIDMiddleware,
		middlewares.LoggingMiddleware,
	)

	postsHandler := handlers.NewPostsHandler(svc.Posts)
	commentsHandler := handlers.NewCommentsHandler(svc.Comments)
	pagesHandler := handlers.NewPagesHandler(svc.Pages)

	routes := httpTransport.NewRoutes(postsHandler, commentsHandler, pagesHandler)
	httpServer.SetupRoutes(routes.Setup)

	return httpServer
}
