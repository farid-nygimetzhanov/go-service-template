package middlewares

import (
	"crypto/rand"
	"fmt"
	"net/http"

	"go-service-template/pkg/ctxutil"
)

const requestIDHeader = "X-Request-ID"

// RequestIDMiddleware добавляет request ID в контекст и заголовок ответа
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(requestIDHeader)

		if requestID == "" {
			requestID = generateUUID()
		}

		ctx := ctxutil.WithRequestID(r.Context(), requestID)
		w.Header().Set(requestIDHeader, requestID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// generateUUID генерирует UUID v4
func generateUUID() string {
	b := make([]byte, 16)

	_, err := rand.Read(b)
	if err != nil {
		return "00000000-0000-0000-0000-000000000000"
	}

	// UUID v4: установка битов версии и варианта
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
