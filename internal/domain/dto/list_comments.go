package dto

import "go-service-template/internal/domain/entity"

type ListCommentsRequest struct {
	PostID int64 `json:"post_id"`
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
}

type ListCommentsResponse struct {
	Comments []entity.Comment `json:"comments"`
	Total    int              `json:"total"`
}
