package ctxutil

import (
	"context"
	"time"
)

// DetachWithTimeoutCtx возвращает контекст, наследующий все ключи и значения родительского контекста ctx, но не отменяющийся при отмене родительского контекста.
// Возвращаемый контекст будет отменен после истечения переданного timeout. Новый timeout обязателен, чтобы было какое-то ограничение на процесс
func DetachWithTimeoutCtx(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	// сначала получим контекст, который не отменяется при отмене родительского
	detCtx := detachedCtx{ctx: ctx}

	// затем добавим новый тайм-аут, что было какое-то ограничение
	return context.WithTimeout(detCtx, timeout)
}

// detachedCtx - реализация context. Context, наследующая родительские ключи и значения, но не отменяющаяся при отмене родительского контекста
type detachedCtx struct {
	ctx context.Context
}

func (d detachedCtx) Deadline() (deadline time.Time, ok bool) {
	return time.Time{}, false
}

func (d detachedCtx) Done() <-chan struct{} {
	return nil
}

func (d detachedCtx) Err() error {
	return nil
}

func (d detachedCtx) Value(key any) any {
	// прокидываем ключ-значение из родительского контекста
	return d.ctx.Value(key)
}

type ctxKey string

const requestIDKey ctxKey = "request_id"

// WithRequestID добавляет request_id в контекст
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// RequestID извлекает request_id из контекста
func RequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

// AddToContext принимает произвольное количество аргументов (ключ-значение) и возвращает context с этими значениями.
func AddToContext(ctx context.Context, args ...any) context.Context {
	if len(args) <= 1 {
		return ctx
	}

	// если аргументов нечетное количество — убираем последний
	if len(args)%2 != 0 {
		args = args[:len(args)-1]
	}

	for i := 0; i < len(args); i += 2 {
		ctx = context.WithValue(ctx, args[i], args[i+1]) //nolint:fatcontext
	}

	return ctx
}
