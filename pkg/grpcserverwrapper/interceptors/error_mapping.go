package interceptors

import (
	"context"
	"errors"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go-service-template/pkg/errlib"
)

// ErrorMappingUnaryInterceptor конвертирует errlib.AppError в gRPC status с правильным кодом.
func ErrorMappingUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return resp, mapToGrpcStatus(err)
		}
		return resp, nil
	}
}

// ErrorMappingStreamInterceptor конвертирует errlib.AppError в gRPC status для stream.
func ErrorMappingStreamInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		err := handler(srv, ss)
		if err != nil {
			return mapToGrpcStatus(err)
		}
		return nil
	}
}

func mapToGrpcStatus(err error) error {
	// Если уже gRPC status — возвращаем как есть
	if _, ok := status.FromError(err); ok {
		return err
	}

	var appErr *errlib.AppError
	if !errors.As(err, &appErr) {
		return status.Errorf(codes.Internal, "%s", err.Error())
	}

	code := httpStatusToGrpcCode(appErr.HttpStatusCode)
	return status.Errorf(code, "%s", appErr.Message)
}

func httpStatusToGrpcCode(httpStatus int) codes.Code {
	switch httpStatus {
	case http.StatusBadRequest:
		return codes.InvalidArgument
	case http.StatusUnauthorized:
		return codes.Unauthenticated
	case http.StatusForbidden:
		return codes.PermissionDenied
	case http.StatusNotFound:
		return codes.NotFound
	case http.StatusConflict:
		return codes.AlreadyExists
	case http.StatusUnprocessableEntity:
		return codes.FailedPrecondition
	case http.StatusTooManyRequests:
		return codes.ResourceExhausted
	case http.StatusServiceUnavailable:
		return codes.Unavailable
	case http.StatusGatewayTimeout:
		return codes.DeadlineExceeded
	default:
		return codes.Internal
	}
}
