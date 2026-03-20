package dto

import "go-service-template/internal/domain/entity"

type ListPostsRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type ListPostsResponse struct {
	Posts []entity.Post `json:"posts"`
	Total int           `json:"total"`
}
