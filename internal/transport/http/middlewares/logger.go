package middlewares

import (
	"log/slog"
	"net/http"
	"time"

	"go-service-template/pkg/timeutil"
)

// statusResponseWriter обёртка для захвата HTTP-статуса ответа
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func newStatusResponseWriter(w http.ResponseWriter) *statusResponseWriter {
	return &statusResponseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// LoggingMiddleware логирует входящие HTTP-запросы с форматированной длительностью
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := newStatusResponseWriter(w)

		next.ServeHTTP(sw, r)

		duration := time.Since(start)

		slog.InfoContext(r.Context(), "HTTP-запрос",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.statusCode,
			"duration", timeutil.FormatDuration(duration),
		)
	})
}
