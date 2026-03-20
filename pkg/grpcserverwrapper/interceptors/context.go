package interceptors

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
)

// Ключи контекста для gRPC metadata
type contextKey string

const (
	RequestIDKey contextKey = "request_id"
	MethodKey    contextKey = "grpc_method"
	PeerAddrKey  contextKey = "peer_addr"
)

// ContextUnaryInterceptor извлекает metadata из gRPC запроса и инжектирует в context.
func ContextUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		ctx = enrichContext(ctx, info.FullMethod)
		return handler(ctx, req)
	}
}

// ContextStreamInterceptor извлекает metadata из gRPC stream запроса и инжектирует в context.
func ContextStreamInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx := enrichContext(ss.Context(), info.FullMethod)
		wrapped := &wrappedServerStream{ServerStream: ss, ctx: ctx}
		return handler(srv, wrapped)
	}
}

func enrichContext(ctx context.Context, method string) context.Context {
	ctx = context.WithValue(ctx, MethodKey, method)

	// Извлекаем request_id из metadata (если передан клиентом)
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("x-request-id"); len(values) > 0 {
			ctx = context.WithValue(ctx, RequestIDKey, values[0])
		}
	}

	// Адрес клиента
	if p, ok := peer.FromContext(ctx); ok {
		ctx = context.WithValue(ctx, PeerAddrKey, p.Addr.String())
	}

	return ctx
}

// wrappedServerStream оборачивает grpc.ServerStream для подмены контекста.
type wrappedServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedServerStream) Context() context.Context {
	return w.ctx
}
