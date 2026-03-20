package grpcserverwrapper

import (
	"time"

	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

type serverConfig struct {
	serviceName string

	// Reflection
	enableReflection bool

	// Keepalive
	maxConnectionIdle     time.Duration
	maxConnectionAge      time.Duration
	maxConnectionAgeGrace time.Duration
	keepaliveTime         time.Duration
	keepaliveTimeout      time.Duration
	minKeepaliveTime      time.Duration

	// Размер сообщений
	maxRecvMsgSize int
	maxSendMsgSize int

	// Tracing
	tracerProvider trace.TracerProvider

	// Пользовательские interceptors
	unaryInterceptors  []grpc.UnaryServerInterceptor
	streamInterceptors []grpc.StreamServerInterceptor
}

// ServerOption — функция для настройки gRPC сервера.
type ServerOption func(*serverConfig)

// WithServiceName устанавливает имя сервиса для tracing.
func WithServiceName(name string) ServerOption {
	return func(c *serverConfig) {
		c.serviceName = name
	}
}

// WithReflection включает/выключает gRPC reflection (по умолчанию включен).
func WithReflection(enabled bool) ServerOption {
	return func(c *serverConfig) {
		c.enableReflection = enabled
	}
}

// WithMaxConnectionIdle — время простоя соединения до его закрытия.
func WithMaxConnectionIdle(d time.Duration) ServerOption {
	return func(c *serverConfig) {
		c.maxConnectionIdle = d
	}
}

// WithMaxConnectionAge — максимальное время жизни соединения (для балансировки нагрузки).
func WithMaxConnectionAge(d time.Duration) ServerOption {
	return func(c *serverConfig) {
		c.maxConnectionAge = d
	}
}

// WithKeepaliveTime — интервал keepalive пингов.
func WithKeepaliveTime(d time.Duration) ServerOption {
	return func(c *serverConfig) {
		c.keepaliveTime = d
	}
}

// WithKeepaliveTimeout — таймаут ответа на keepalive пинг.
func WithKeepaliveTimeout(d time.Duration) ServerOption {
	return func(c *serverConfig) {
		c.keepaliveTimeout = d
	}
}

// WithMaxRecvMsgSize — максимальный размер входящего сообщения (по умолчанию 4MB).
func WithMaxRecvMsgSize(size int) ServerOption {
	return func(c *serverConfig) {
		c.maxRecvMsgSize = size
	}
}

// WithMaxSendMsgSize — максимальный размер исходящего сообщения (по умолчанию 4MB).
func WithMaxSendMsgSize(size int) ServerOption {
	return func(c *serverConfig) {
		c.maxSendMsgSize = size
	}
}

// WithTracerProvider включает OpenTelemetry tracing с указанным провайдером.
func WithTracerProvider(tp trace.TracerProvider) ServerOption {
	return func(c *serverConfig) {
		c.tracerProvider = tp
	}
}

// WithUnaryInterceptors добавляет пользовательские unary interceptors (после базовых).
func WithUnaryInterceptors(interceptors ...grpc.UnaryServerInterceptor) ServerOption {
	return func(c *serverConfig) {
		c.unaryInterceptors = append(c.unaryInterceptors, interceptors...)
	}
}

// WithStreamInterceptors добавляет пользовательские stream interceptors (после базовых).
func WithStreamInterceptors(interceptors ...grpc.StreamServerInterceptor) ServerOption {
	return func(c *serverConfig) {
		c.streamInterceptors = append(c.streamInterceptors, interceptors...)
	}
}
