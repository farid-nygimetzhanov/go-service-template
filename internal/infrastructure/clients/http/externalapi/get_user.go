package externalapi

import (
	"context"
	"fmt"
	"log/slog"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

// GetUser запрашивает пользователя по ID через REST API
func (c *Client) GetUser(ctx context.Context, req dto.GetUserRequest) (*dto.GetUserResponse, error) {
	var user userResponse

	resp := c.httpClient.
		Get(fmt.Sprintf("%s/api/users/%d", c.baseURL, req.ID)).
		WithResponseJSON(&user).
		Do(ctx)

	if resp.HasError() {
		return nil, fmt.Errorf("externalapi.GetUser: %w", resp.Error)
	}

	if !resp.IsSuccess() {
		return nil, fmt.Errorf("externalapi.GetUser: status %d", resp.StatusCode)
	}

	slog.InfoContext(ctx, "получен пользователь из внешнего API", "user_id", user.ID)

	return &dto.GetUserResponse{
		User: entity.User{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
	}, nil
}
