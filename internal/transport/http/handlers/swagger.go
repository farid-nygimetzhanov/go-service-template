package handlers

import (
	"go-service-template/pkg/httpserverwrapper"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "go-service-template/docs" // side effect для swagger init()
)

// @title Blog Service API
// @version 1.0
// @description API блог-сервиса
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Provide a valid JWT token like: "Bearer {your_token}"

// SwaggerHandler обслуживает Swagger UI
func SwaggerHandler(c *httpserverwrapper.Context) error {
	swaggerHandler := httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.PersistAuthorization(true),
	)

	swaggerHandler.ServeHTTP(c.ResponseWriter, c.Request)
	c.MarkResponded()

	return nil
}
