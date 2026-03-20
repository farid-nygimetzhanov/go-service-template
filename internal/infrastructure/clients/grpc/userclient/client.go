package userclient

import (
	"context"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// UserInfo - пример структуры ответа от внешнего gRPC сервиса
type UserInfo struct {
	ID    int64
	Name  string
	Email string
}

// Client - gRPC клиент для сервиса пользователей
type Client struct {
	conn *grpc.ClientConn
}

// NewClient создаёт подключение к gRPC сервису пользователей
func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("userclient.NewClient: %w", err)
	}

	slog.Info("подключение к gRPC сервису пользователей", "addr", addr)

	return &Client{conn: conn}, nil
}

// Close закрывает соединение
func (c *Client) Close(ctx context.Context) error {
	slog.InfoContext(ctx, "закрытие gRPC клиента пользователей...")

	if c.conn != nil {
		err := c.conn.Close()
		if err != nil {
			slog.ErrorContext(ctx, "ошибка закрытия gRPC клиента", "error", err)
			return fmt.Errorf("userclient.Close: %w", err)
		}
	}

	slog.InfoContext(ctx, "gRPC клиент пользователей закрыт")

	return nil
}
