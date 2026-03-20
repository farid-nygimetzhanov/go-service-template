package httphooks

import (
	"go-service-template/pkg/httpclientwrapper"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("httpclient")

// TracerBeforeHook создаёт span для исходящего HTTP запроса
func TracerBeforeHook(ctx *httpclientwrapper.HttpClientContext) error {
	spanCtx, _ := tracer.Start(ctx.Context, "HTTP "+ctx.RequestMethod,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			semconv.HTTPRequestMethodKey.String(ctx.RequestMethod),
			semconv.URLFull(ctx.RequestURL),
		),
	)

	ctx.Context = spanCtx

	return nil
}

// TracerAfterHook завершает span с информацией об ответе
func TracerAfterHook(ctx *httpclientwrapper.HttpClientContext) error {
	span := trace.SpanFromContext(ctx.Context)
	defer span.End()

	span.SetAttributes(
		semconv.HTTPResponseStatusCode(ctx.ResponseStatusCode),
		attribute.Int("http.response.body.size", len(ctx.ResponseBody)),
	)

	return nil
}
