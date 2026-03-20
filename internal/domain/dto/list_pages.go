package dto

import "go-service-template/internal/domain/entity"

type ListPagesRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type ListPagesResponse struct {
	Pages []entity.Page `json:"pages"`
	Total int           `json:"total"`
}
