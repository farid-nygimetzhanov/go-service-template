package httphooks

import (
	"log/slog"
	nethttp "net/http"
	"time"

	"go-service-template/pkg/httpclientwrapper"
)

const maxBodyLogSize = 4096

// LoggerBeforeHook логирует исходящий HTTP запрос
func LoggerBeforeHook(ctx *httpclientwrapper.HttpClientContext) error {
	slog.InfoContext(ctx.Context, "HTTP request start",
		slog.String("method", ctx.RequestMethod),
		slog.String("url", ctx.RequestURL),
		slog.Int("body_size", len(ctx.RequestBody)),
		slog.String("body", truncateBody(ctx.RequestBody)),
	)

	return nil
}

// LoggerAfterHook логирует ответ HTTP запроса
func LoggerAfterHook(ctx *httpclientwrapper.HttpClientContext) error {
	duration := time.Since(ctx.RequestStartTime)

	logLevel := slog.LevelInfo
	if ctx.ResponseStatusCode >= nethttp.StatusBadRequest {
		logLevel = slog.LevelError
	}

	attrs := []slog.Attr{
		slog.String("method", ctx.RequestMethod),
		slog.String("url", ctx.RequestURL),
		slog.Int("status_code", ctx.ResponseStatusCode),
		slog.Int("body_size", len(ctx.ResponseBody)),
		slog.String("duration", duration.String()),
		slog.String("body", truncateBody(ctx.ResponseBody)),
	}

	if ctx.ResponseError != nil {
		attrs = append(attrs, slog.String("error", ctx.ResponseError.Error()))
	}

	slog.LogAttrs(ctx.Context, logLevel, "HTTP request end", attrs...)

	return nil
}

// truncateBody обрезает body для логирования
func truncateBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}

	if len(body) > maxBodyLogSize {
		return string(body[:maxBodyLogSize]) + "...[truncated]"
	}

	return string(body)
}
