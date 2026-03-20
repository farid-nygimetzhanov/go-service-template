package dto

import "go-service-template/internal/domain/entity"

type GetPostResponse struct {
	Post entity.Post `json:"post"`
}
