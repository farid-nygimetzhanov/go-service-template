package middlewares

import (
	"log/slog"
	"net/http"
	"strings"
)

// AuthMiddleware проверяет наличие Bearer токена в заголовке Authorization
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			slog.WarnContext(r.Context(), "запрос без токена авторизации", "path", r.URL.Path)
			http.Error(w, `{"error":"отсутствует токен авторизации"}`, http.StatusUnauthorized)

			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			slog.WarnContext(r.Context(), "некорректный формат токена", "path", r.URL.Path)
			http.Error(w, `{"error":"некорректный формат токена"}`, http.StatusUnauthorized)

			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" {
			slog.WarnContext(r.Context(), "пустой токен", "path", r.URL.Path)
			http.Error(w, `{"error":"пустой токен"}`, http.StatusUnauthorized)

			return
		}

		// TODO: валидация токена (JWT, Keycloak и т.д.)

		next.ServeHTTP(w, r)
	})
}
