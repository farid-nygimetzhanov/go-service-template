package middlewares

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"go-service-template/pkg/traceutil"
)

// RecoveryMiddleware перехватывает паники и возвращает 500
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec != nil {
				slog.ErrorContext(r.Context(), "паника в обработчике HTTP-запроса",
					slog.Any("panic", rec),
					traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
				)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error": "internal server error",
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}
