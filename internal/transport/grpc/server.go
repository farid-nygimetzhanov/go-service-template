package grpc

import (
	"go-service-template/config"
	blogv1 "go-service-template/gen/blog/v1"
	"go-service-template/internal/domain"
	"go-service-template/internal/transport/grpc/handlers"
	"go-service-template/pkg/grpcserverwrapper"
)

// NewServer создаёт gRPC сервер с настройками из конфига и регистрирует сервисы
func NewServer(cfg config.GrpcServerConfig, postService domain.PostServiceInterface) *grpcserverwrapper.Server {
	srv := grpcserverwrapper.NewServer(cfg.Port,
		grpcserverwrapper.WithMaxConnectionIdle(cfg.MaxConnectionIdle),
		grpcserverwrapper.WithMaxConnectionAge(cfg.MaxConnectionAge),
		grpcserverwrapper.WithKeepaliveTime(cfg.KeepaliveTime),
		grpcserverwrapper.WithKeepaliveTimeout(cfg.KeepaliveTimeout),
		grpcserverwrapper.WithMaxRecvMsgSize(cfg.MaxRecvMsgSize),
		grpcserverwrapper.WithMaxSendMsgSize(cfg.MaxSendMsgSize),
	)

	blogv1.RegisterBlogServiceServer(srv.GrpcServer(), handlers.NewBlogHandler(postService))

	return srv
}
