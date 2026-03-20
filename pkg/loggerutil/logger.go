package loggerutil

import (
	"context"
	"log/slog"
	"os"
)

type ContextHandler struct {
	BaseLoggerHandler    slog.Handler
	InjectAttrsByCtxFunc func(ctx context.Context, r slog.Record) slog.Record
}

func NewLogger(
	injectAttrsByCtxFunc func(ctx context.Context, r slog.Record) slog.Record,
	replaceAttrFunc func(groups []string, a slog.Attr) slog.Attr,
) *slog.Logger {
	baseHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: replaceAttrFunc,
	})

	slogLogger := slog.New(&ContextHandler{
		BaseLoggerHandler:    baseHandler,
		InjectAttrsByCtxFunc: injectAttrsByCtxFunc,
	})
	slog.SetDefault(slogLogger)

	return slogLogger
}

// Handle обработчик вызывается при каждом вызове slog с ctx
func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	// Пробросим все нужные атрибуты из контекста
	r = h.InjectAttrsByCtxFunc(ctx, r)

	// Вызываем стандартный обработчик
	return h.BaseLoggerHandler.Handle(ctx, r)
}

func (h *ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h.BaseLoggerHandler.WithAttrs(attrs)
}

func (h *ContextHandler) WithGroup(name string) slog.Handler {
	return h.BaseLoggerHandler.WithGroup(name)
}

func (h *ContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.BaseLoggerHandler.Enabled(ctx, level)
}
