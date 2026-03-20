package boot

import (
	"fmt"
	"log/slog"
	"os"

	"go-service-template/config"
	"go-service-template/internal/infrastructure/clients/grpc/userclient"
	"go-service-template/pkg/colorutil"
)

// InitGRPCUserClient создаёт gRPC клиент для сервиса пользователей
func InitGRPCUserClient(cfg config.UserServiceGrpcClient) *userclient.Client {
	client, err := userclient.NewClient(cfg.Host)
	if err != nil {
		errMsg := "Error init gRPC user client: " + err.Error()
		fmt.Println(colorutil.Red(errMsg))
		slog.Error(errMsg)

		os.Exit(1)
	}

	fmt.Println(colorutil.Green("gRPC user client init successfully!"))

	return client
}
