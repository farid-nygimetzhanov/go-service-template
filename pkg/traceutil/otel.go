package traceutil

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// ParseTraceparent разбирает W3C Trace Context (traceparent header).
// Формат: version-traceId-spanId-traceFlags (00-xxx-xxx-01)
func ParseTraceparent(header string) (trace.SpanContext, error) {
	// Минимальная длина: "00-32hex-16hex-2hex" = 55
	if len(header) < 55 { //nolint:mnd
		return trace.SpanContext{}, errInvalidTraceparent
	}

	parts := splitByDash(header)
	if len(parts) != 4 { //nolint:mnd
		return trace.SpanContext{}, errInvalidTraceparent
	}

	traceID, err := trace.TraceIDFromHex(parts[1])
	if err != nil {
		return trace.SpanContext{}, err
	}

	spanID, err := trace.SpanIDFromHex(parts[2])
	if err != nil {
		return trace.SpanContext{}, err
	}

	var flags trace.TraceFlags
	if parts[3] == "01" {
		flags = trace.FlagsSampled
	}

	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: flags,
		Remote:     true,
	})

	return sc, nil
}

// InjectRemoteSpanContext извлекает traceparent из строки и внедряет в context как remote span.
func InjectRemoteSpanContext(ctx context.Context, traceparent string) context.Context {
	if traceparent == "" {
		return ctx
	}

	spanCtx, err := ParseTraceparent(traceparent)
	if err != nil {
		return ctx
	}

	return trace.ContextWithRemoteSpanContext(ctx, spanCtx)
}

// RPCAttributes возвращает стандартные OTel атрибуты для RPC вызова.
func RPCAttributes(system, method string) []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String("rpc.system", system),
		attribute.String("rpc.method", method),
	}
}

// RecordSpanError записывает ошибку в span и устанавливает статус Error.
func RecordSpanError(span trace.Span, err error, attrs ...attribute.KeyValue) {
	span.SetStatus(otelcodes.Error, err.Error())
	span.RecordError(err)
	if len(attrs) > 0 {
		span.SetAttributes(attrs...)
	}
}

func splitByDash(s string) []string {
	var parts []string
	start := 0
	for i := range s {
		if s[i] == '-' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

type constError string

func (e constError) Error() string { return string(e) }

var errInvalidTraceparent constError = "невалидный traceparent header"
