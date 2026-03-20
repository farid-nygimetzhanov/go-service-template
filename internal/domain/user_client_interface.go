package domain

import (
	"context"

	"go-service-template/internal/domain/dto"
)

type UserClientInterface interface {
	GetUser(ctx context.Context, req dto.GetUserRequest) (*dto.GetUserResponse, error)
}
