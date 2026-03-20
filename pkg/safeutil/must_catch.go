package safeutil

import (
	"context"
	"fmt"
	"log/slog"

	"go-service-template/pkg/traceutil"
)

// Safe выполняет функцию с recover от panic.
func Safe(f func()) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("recovered PANIC from goroutine",
				slog.Any("panic", r),
				traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
			)
		}
	}()
	f()
}

// SafeFunc оборачивает функцию с recover от panic. Возвращает обёрнутую функцию.
func SafeFunc(f func() error) func() error {
	return func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("recovered PANIC from goroutine",
					slog.Any("panic", r),
					traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
				)
				err = fmt.Errorf("recovered PANIC from goroutine: %v", r)
			}
		}()
		return f()
	}
}

// SafeContext выполняет функцию с recover от panic. Логирует с контекстом.
func SafeContext(ctx context.Context, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "recovered PANIC from goroutine",
				slog.Any("panic", r),
				traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
			)
		}
	}()
	fn()
}

// SafeContextFunc оборачивает функцию с recover от panic. Логирует с контекстом. Возвращает обёрнутую функцию.
func SafeContextFunc(ctx context.Context, f func() error) func() error {
	return func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.ErrorContext(ctx, "recovered PANIC from goroutine",
					slog.Any("panic", r),
					traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
				)
				err = fmt.Errorf("recovered PANIC from goroutine: %v", r)
			}
		}()
		return f()
	}
}
