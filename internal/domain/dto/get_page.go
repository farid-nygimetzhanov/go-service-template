package dto

import "go-service-template/internal/domain/entity"

type GetPageResponse struct {
	Page entity.Page `json:"page"`
}
