package userclient

import (
	"context"
	"log/slog"
)

// GetUser - пример вызова метода внешнего gRPC сервиса.
// В реальном проекте здесь будет вызов сгенерированного protobuf клиента:
//
//	client := userpb.NewUserServiceClient(c.conn)
//	resp, err := client.GetUser(ctx, &userpb.GetUserRequest{Id: id})
func (c *Client) GetUser(ctx context.Context, id int64) (*UserInfo, error) {
	_ = ctx
	_ = id

	// TODO: заменить на реальный вызов после генерации proto
	slog.Warn("userclient.GetUser: используется заглушка, сгенерируйте proto файлы")

	return &UserInfo{
		ID:    id,
		Name:  "stub-user",
		Email: "stub@example.com",
	}, nil
}
