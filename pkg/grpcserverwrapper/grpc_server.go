package grpcserverwrapper

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"

	"go-service-template/pkg/colorutil"
	"go-service-template/pkg/grpcserverwrapper/interceptors"
)

type Server struct {
	port       string
	grpcServer *grpc.Server
	health     *health.Server
	config     *serverConfig
}

func NewServer(port uint, opts ...ServerOption) *Server {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	// Базовые interceptors (recovery, logging, context, error mapping)
	unaryInterceptors := []grpc.UnaryServerInterceptor{
		interceptors.RecoveryUnaryInterceptor(),
		interceptors.ContextUnaryInterceptor(),
		interceptors.LoggingUnaryInterceptor(),
		interceptors.ErrorMappingUnaryInterceptor(),
	}

	streamInterceptors := []grpc.StreamServerInterceptor{
		interceptors.RecoveryStreamInterceptor(),
		interceptors.ContextStreamInterceptor(),
		interceptors.LoggingStreamInterceptor(),
		interceptors.ErrorMappingStreamInterceptor(),
	}

	// Tracing interceptor (если передан TracerProvider)
	if cfg.tracerProvider != nil {
		unaryInterceptors = append(
			[]grpc.UnaryServerInterceptor{interceptors.TracingUnaryInterceptor(cfg.tracerProvider, cfg.serviceName)},
			unaryInterceptors...,
		)
		streamInterceptors = append(
			[]grpc.StreamServerInterceptor{interceptors.TracingStreamInterceptor(cfg.tracerProvider, cfg.serviceName)},
			streamInterceptors...,
		)
	}

	// Пользовательские interceptors добавляются после базовых
	unaryInterceptors = append(unaryInterceptors, cfg.unaryInterceptors...)
	streamInterceptors = append(streamInterceptors, cfg.streamInterceptors...)

	serverOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(unaryInterceptors...),
		grpc.ChainStreamInterceptor(streamInterceptors...),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle:     cfg.maxConnectionIdle,
			MaxConnectionAge:      cfg.maxConnectionAge,
			MaxConnectionAgeGrace: cfg.maxConnectionAgeGrace,
			Time:                  cfg.keepaliveTime,
			Timeout:               cfg.keepaliveTimeout,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             cfg.minKeepaliveTime,
			PermitWithoutStream: true,
		}),
	}

	if cfg.maxRecvMsgSize > 0 {
		serverOpts = append(serverOpts, grpc.MaxRecvMsgSize(cfg.maxRecvMsgSize))
	}

	if cfg.maxSendMsgSize > 0 {
		serverOpts = append(serverOpts, grpc.MaxSendMsgSize(cfg.maxSendMsgSize))
	}

	grpcSrv := grpc.NewServer(serverOpts...)

	// Health check сервис
	healthSrv := health.NewServer()
	healthpb.RegisterHealthServer(grpcSrv, healthSrv)

	// Reflection (для grpcurl/grpcui)
	if cfg.enableReflection {
		reflection.Register(grpcSrv)
	}

	return &Server{
		port:       strconv.Itoa(int(port)), //nolint:gosec
		grpcServer: grpcSrv,
		health:     healthSrv,
		config:     cfg,
	}
}

// GrpcServer возвращает внутренний *grpc.Server для регистрации proto-сервисов.
func (s *Server) GrpcServer() *grpc.Server {
	return s.grpcServer
}

// HealthServer возвращает health сервер для управления статусом.
func (s *Server) HealthServer() *health.Server {
	return s.health
}

// Start запускает gRPC сервер. Совместим с safeutil.GracefullyShutdown.Go().
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", "0.0.0.0:"+s.port) //nolint:noctx
	if err != nil {
		return fmt.Errorf("grpc: не удалось открыть порт %s: %w", s.port, err)
	}

	s.health.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	fmt.Println(colorutil.Teal("gRPC Server listen on port ", s.port, " ..."))
	return s.grpcServer.Serve(listener)
}

// Stop корректно останавливает gRPC сервер. Совместим с safeutil.GracefullyShutdown.MustClose().
func (s *Server) Stop(_ context.Context) error {
	slog.Info("grpc server: остановка...")
	s.health.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	s.grpcServer.GracefulStop()
	slog.Info("grpc server: остановлен")
	return nil
}

func defaultConfig() *serverConfig {
	return &serverConfig{
		enableReflection:      true,
		maxConnectionIdle:     5 * time.Minute,
		maxConnectionAge:      30 * time.Minute,
		maxConnectionAgeGrace: 10 * time.Second,
		keepaliveTime:         1 * time.Minute,
		keepaliveTimeout:      20 * time.Second,
		minKeepaliveTime:      30 * time.Second,
	}
}
