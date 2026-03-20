package main

import (
	"context"
	"go-service-template/internal/infrastructure/clients/http/externalapi"
	"go-service-template/internal/infrastructure/repository/postgres"
	grpcTransport "go-service-template/internal/transport/grpc"

	"go-service-template/cmd/blog/boot"
	"go-service-template/pkg/safeutil"
	"go-service-template/pkg/traceutil"
)

func main() {
	// Init
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	gracefully := safeutil.NewGracefullyShutdown(ctx)

	boot.InitLogger()
	cfg := boot.InitConfig()
	traceutil.Configure(cfg.Environment, cfg.ServiceName)

	stopPyroscope := boot.InitPyroscope(cfg)
	gracefully.MustClose(stopPyroscope)

	// База данных
	db := boot.InitPostgresDB(cfg.DB)
	boot.RunMigrations(db.DB)

	// Репозитории
	mainRepo := postgres.NewMainRepo(db)
	gracefully.MustClose(mainRepo.Close)

	// Клиенты
	mainHttpClient := boot.InitHttpClient(cfg.HttpClient)
	userAPIClient := externalapi.NewClient(mainHttpClient, cfg.UserServiceHttpClient.Host)

	grpcUserClient := boot.InitGRPCUserClient(cfg.UserServiceGrpcClient)
	gracefully.MustClose(grpcUserClient.Close)

	// Сервисы
	services := boot.InitServices(mainRepo, userAPIClient)

	// HTTP сервер
	httpServer := boot.InitHTTPServer(cfg.HttpServer, services)
	gracefully.Go(httpServer.Start)
	gracefully.MustClose(httpServer.Stop)

	// gRPC сервер
	grpcServer := grpcTransport.NewServer(cfg.GrpcServer, services.Posts)
	gracefully.Go(grpcServer.Start)
	gracefully.MustClose(grpcServer.Stop)

	// Kafka consumer
	consumer := boot.InitKafkaConsumer(cfg.Kafka)
	gracefully.GoContext(consumer.Listen)
	gracefully.MustClose(consumer.Close)

	gracefully.Wait()
}
