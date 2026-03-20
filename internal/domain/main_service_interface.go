package domain

import (
	"context"

	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"
)

type PostServiceInterface interface {
	Create(ctx context.Context, req dto.CreatePostRequest) (*entity.Post, error)
	GetByID(ctx context.Context, id int64) (*entity.Post, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Post, error)
	List(ctx context.Context, req dto.ListPostsRequest) (*dto.ListPostsResponse, error)
	Update(ctx context.Context, req dto.UpdatePostRequest) (*entity.Post, error)
	Delete(ctx context.Context, id int64) error
}

type PageServiceInterface interface {
	Create(ctx context.Context, req dto.CreatePageRequest) (*entity.Page, error)
	GetByID(ctx context.Context, id int64) (*entity.Page, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Page, error)
	List(ctx context.Context, req dto.ListPagesRequest) (*dto.ListPagesResponse, error)
	Update(ctx context.Context, req dto.UpdatePageRequest) (*entity.Page, error)
}

type CommentServiceInterface interface {
	Create(ctx context.Context, req dto.CreateCommentRequest) (*entity.Comment, error)
	ListByPostID(ctx context.Context, req dto.ListCommentsRequest) (*dto.ListCommentsResponse, error)
	Delete(ctx context.Context, id int64) error
}
