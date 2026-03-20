package dto

import "go-service-template/internal/domain/entity"

type GetCommentResponse struct {
	Comment entity.Comment `json:"comment"`
}
