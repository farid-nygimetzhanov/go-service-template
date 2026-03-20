package interceptors

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"go-service-template/pkg/traceutil"
)

// TracingUnaryInterceptor создаёт OpenTelemetry span для каждого unary RPC вызова.
func TracingUnaryInterceptor(tp trace.TracerProvider, serviceName string) grpc.UnaryServerInterceptor {
	tracer := tp.Tracer(tracerName(serviceName))

	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx = extractTraceContext(ctx)

		attrs := traceutil.RPCAttributes("grpc", info.FullMethod)
		attrs = appendPeerAddr(ctx, attrs)

		ctx, span := tracer.Start(ctx, info.FullMethod,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(attrs...),
		)
		defer span.End()

		resp, err := handler(ctx, req)
		if err != nil {
			recordGrpcError(span, err)
		}

		return resp, err
	}
}

// TracingStreamInterceptor создаёт OpenTelemetry span для каждого stream RPC вызова.
func TracingStreamInterceptor(tp trace.TracerProvider, serviceName string) grpc.StreamServerInterceptor {
	tracer := tp.Tracer(tracerName(serviceName))

	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx := extractTraceContext(ss.Context())

		attrs := traceutil.RPCAttributes("grpc", info.FullMethod)
		attrs = appendPeerAddr(ctx, attrs)

		ctx, span := tracer.Start(ctx, info.FullMethod,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(attrs...),
		)
		defer span.End()

		wrapped := &wrappedServerStream{ServerStream: ss, ctx: ctx}

		err := handler(srv, wrapped)
		if err != nil {
			recordGrpcError(span, err)
		}

		return err
	}
}

func tracerName(serviceName string) string {
	if serviceName != "" {
		return serviceName
	}
	return "grpcserverwrapper"
}

// extractTraceContext извлекает traceparent из gRPC metadata и внедряет в context.
func extractTraceContext(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}

	values := md.Get("traceparent")
	if len(values) == 0 {
		return ctx
	}

	return traceutil.InjectRemoteSpanContext(ctx, values[0])
}

func appendPeerAddr(ctx context.Context, attrs []attribute.KeyValue) []attribute.KeyValue {
	if p, ok := peer.FromContext(ctx); ok {
		attrs = append(attrs, attribute.String("net.peer.addr", p.Addr.String()))
	}
	return attrs
}

func recordGrpcError(span trace.Span, err error) {
	st, _ := status.FromError(err)
	traceutil.RecordSpanError(span, err,
		attribute.String("rpc.grpc.status_code", st.Code().String()),
	)
}
