package interceptors

import (
	"context"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go-service-template/pkg/traceutil"
)

// RecoveryUnaryInterceptor перехватывает panic в unary обработчиках и возвращает Internal ошибку.
func RecoveryUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.ErrorContext(ctx, "grpc: panic recovered",
					slog.String("method", info.FullMethod),
					slog.Any("error", r),
					traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
				)
				err = status.Errorf(codes.Internal, "внутренняя ошибка сервера")
			}
		}()

		return handler(ctx, req)
	}
}

// RecoveryStreamInterceptor перехватывает panic в stream обработчиках.
func RecoveryStreamInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) (err error) {
		defer func() {
			if r := recover(); r != nil {
				slog.ErrorContext(ss.Context(), "grpc: panic recovered (stream)",
					slog.String("method", info.FullMethod),
					slog.Any("error", r),
					traceutil.ConciseStackSlogGroupAttr("stack", 3, 10),
				)
				err = status.Errorf(codes.Internal, "внутренняя ошибка сервера")
			}
		}()

		return handler(srv, ss)
	}
}
