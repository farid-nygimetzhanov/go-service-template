package posts

import (
	"context"
	"fmt"
	"time"

	"go-service-template/internal/domain"
	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

// CreateWithComment создаёт пост и первый комментарий к нему в одной транзакции.
func (s *Service) CreateWithComment(ctx context.Context, req dto.CreatePostWithCommentRequest) (*entity.Post, *entity.Comment, error) {
	// Проверяем существование автора через внешний сервис
	userResp, err := s.userClient.GetUser(ctx, dto.GetUserRequest{ID: req.AuthorID})
	if err != nil {
		return nil, nil, fmt.Errorf("posts.Service.CreateWithComment: автор не найден: %w", err)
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

	comment := &entity.Comment{
		AuthorName: req.CommentAuthor,
		Content:    req.CommentContent,
		CreatedAt:  now,
	}

	err = s.repo.WithTx(func(tx domain.MainRepositoryInterface) error {
		// Создаём пост — после вызова post.ID будет заполнен через RETURNING
		if err := tx.Posts().Create(ctx, post); err != nil {
			return fmt.Errorf("создание поста: %w", err)
		}

		// Привязываем комментарий к созданному посту
		comment.PostID = post.ID

		if err := tx.Comments().Create(ctx, comment); err != nil {
			return fmt.Errorf("создание комментария: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("posts.Service.CreateWithComment: %w", err)
	}

	return post, comment, nil
}
