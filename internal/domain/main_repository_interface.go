package domain

import (
	"context"
	"go-service-template/internal/domain/entity"
)

// MainRepositoryInterface агрегирует все репозитории и предоставляет транзакции (общий интерфейс для одного БД)
type MainRepositoryInterface interface {
	Close(ctx context.Context) error
	WithTx(fn func(tx MainRepositoryInterface) error) error

	Posts() PostRepositoryInterface
	Comments() CommentRepositoryInterface
	Pages() PageRepositoryInterface
}

type PageRepositoryInterface interface {
	Create(ctx context.Context, page *entity.Page) error
	GetByID(ctx context.Context, id int64) (*entity.Page, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Page, error)
	List(ctx context.Context, limit, offset int) ([]entity.Page, int, error)
	Update(ctx context.Context, page *entity.Page) error
}

type CommentRepositoryInterface interface {
	Create(ctx context.Context, comment *entity.Comment) error
	ListByPostID(ctx context.Context, postID int64, limit, offset int) ([]entity.Comment, int, error)
	Delete(ctx context.Context, id int64) error
	DeleteByPostID(ctx context.Context, postID int64) error
}

type PostRepositoryInterface interface {
	Create(ctx context.Context, post *entity.Post) error
	GetByID(ctx context.Context, id int64) (*entity.Post, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Post, error)
	List(ctx context.Context, limit, offset int) ([]entity.Post, int, error)
	Update(ctx context.Context, post *entity.Post) error
	Delete(ctx context.Context, id int64) error
}
