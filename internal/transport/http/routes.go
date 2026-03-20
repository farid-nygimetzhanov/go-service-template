package http

import (
	"go-service-template/internal/transport/http/handlers"
	"go-service-template/internal/transport/http/middlewares"
	"go-service-template/pkg/httpserverwrapper"
)

type Routes struct {
	postsHandler    *handlers.PostsHandler
	commentsHandler *handlers.CommentsHandler
	pagesHandler    *handlers.PagesHandler
}

func NewRoutes(
	postsHandler *handlers.PostsHandler,
	commentsHandler *handlers.CommentsHandler,
	pagesHandler *handlers.PagesHandler,
) *Routes {
	return &Routes{
		postsHandler:    postsHandler,
		commentsHandler: commentsHandler,
		pagesHandler:    pagesHandler,
	}
}

// Setup регистрирует маршруты через ServerRouter
func (rt *Routes) Setup(router *httpserverwrapper.ServerRouter) {
	// Swagger
	router.Get("/swagger/*", handlers.SwaggerHandler)

	// Health check
	router.Get("/health/live", handlers.HealthLive)
	router.Get("/health/ready", handlers.HealthReady)

	// API v1
	router.Group("/api/v1", func(r *httpserverwrapper.ServerRouter) {
		// Посты (публичные GET, защищённые мутации)
		r.Group("/posts", func(r *httpserverwrapper.ServerRouter) {
			r.Get("/", rt.postsHandler.List)
			r.Get("/{id}", rt.postsHandler.GetByID)

			// Комментарии к посту (публичные)
			r.Get("/{postID}/comments", rt.commentsHandler.ListByPostID)
			r.Post("/{postID}/comments", rt.commentsHandler.Create)
		})

		// Защищённые операции с постами
		r.Group("/posts", func(r *httpserverwrapper.ServerRouter) {
			r.Post("/", rt.postsHandler.Create)
			r.Put("/{id}", rt.postsHandler.Update)
			r.Delete("/{id}", rt.postsHandler.Delete)
		}, middlewares.AuthMiddleware)

		// Удаление комментария (защищённое)
		r.Group("/comments", func(r *httpserverwrapper.ServerRouter) {
			r.Delete("/{id}", rt.commentsHandler.Delete)
		}, middlewares.AuthMiddleware)

		// Страницы (вся группа защищена)
		r.Group("/pages", func(r *httpserverwrapper.ServerRouter) {
			r.Get("/", rt.pagesHandler.List)
			r.Post("/", rt.pagesHandler.Create)
			r.Get("/{id}", rt.pagesHandler.GetByID)
			r.Put("/{id}", rt.pagesHandler.Update)
		}, middlewares.AuthMiddleware)
	})
}
