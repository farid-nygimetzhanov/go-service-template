package posts

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

func (s *Service) Create(ctx context.Context, req dto.CreatePostRequest) (*entity.Post, error) {
	// Проверяем существование автора через внешний сервис
	userResp, err := s.userClient.GetUser(ctx, dto.GetUserRequest{ID: req.AuthorID})
	if err != nil {
		return nil, fmt.Errorf("posts.Service.Create: автор не найден: %w", err)
	}

	status := req.Status
	if status == "" {
		status = "draft"
	}

	now := time.Now()

	post := &entity.Post{
		Title:     req.Title,
		Slug:      generateSlug(fmt.Sprintf("%s-%d", req.Title, now.Unix())),
		Content:   req.Content,
		AuthorID:  userResp.User.ID,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err = s.repo.Posts().Create(ctx, post)
	if err != nil {
		return nil, fmt.Errorf("posts.Service.Create: %w", err)
	}

	return post, nil
}
