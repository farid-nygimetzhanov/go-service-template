package dto

import "go-service-template/internal/domain/entity"

type GetUserRequest struct {
	ID int64 `json:"id"`
}

type GetUserResponse struct {
	User entity.User `json:"user"`
}
