package boot

import (
	"context"
	"log/slog"

	"go-service-template/pkg/ctxutil"
	"go-service-template/pkg/loggerutil"
	"go-service-template/pkg/sanitizer"
)

// InitLogger настраивает slog через loggerutil с инжекцией request_id из контекста
func InitLogger() {
	loggerutil.NewLogger(
		func(ctx context.Context, r slog.Record) slog.Record {
			// Пробрасываем request_id из контекста в каждую лог-запись
			if reqID := ctxutil.RequestID(ctx); reqID != "" {
				r.AddAttrs(slog.String("request_id", reqID))
			}
			return r
		},
		func(groups []string, a slog.Attr) slog.Attr {
			// Обрезка длинных полей в логах
			return sanitizer.TrimAttrLargeFields(a)
		},
	)
}
