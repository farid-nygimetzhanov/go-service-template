package interceptors

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// LoggingUnaryInterceptor логирует каждый unary RPC вызов: метод, длительность, статус.
func LoggingUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		st, _ := status.FromError(err)

		logLevel := slog.LevelInfo
		if err != nil {
			logLevel = slog.LevelError
		}

		slog.Log(ctx, logLevel, "grpc request",
			"method", info.FullMethod,
			"code", st.Code().String(),
			"duration", duration.String(),
		)

		return resp, err
	}
}

// LoggingStreamInterceptor логирует каждый stream RPC вызов.
func LoggingStreamInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		err := handler(srv, ss)

		duration := time.Since(start)
		st, _ := status.FromError(err)

		logLevel := slog.LevelInfo
		if err != nil {
			logLevel = slog.LevelError
		}

		slog.Log(ss.Context(), logLevel, "grpc stream",
			"method", info.FullMethod,
			"code", st.Code().String(),
			"duration", duration.String(),
		)

		return err
	}
}
