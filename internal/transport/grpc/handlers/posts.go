package handlers

import (
	"context"

	blogv1 "go-service-template/gen/blog/v1"
	"go-service-template/internal/domain"
	"go-service-template/internal/domain/dto"
	"go-service-template/internal/domain/entity"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// BlogHandler реализует gRPC сервис BlogService
type BlogHandler struct {
	blogv1.UnimplementedBlogServiceServer
	postService domain.PostServiceInterface
}

// NewBlogHandler создаёт gRPC хендлер для блога
func NewBlogHandler(postService domain.PostServiceInterface) *BlogHandler {
	return &BlogHandler{
		postService: postService,
	}
}

func (h *BlogHandler) GetPost(ctx context.Context, req *blogv1.GetPostRequest) (*blogv1.GetPostResponse, error) {
	post, err := h.postService.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "пост не найден: %v", err)
	}

	return &blogv1.GetPostResponse{
		Post: postToProto(post),
	}, nil
}

func (h *BlogHandler) ListPosts(ctx context.Context, req *blogv1.ListPostsRequest) (*blogv1.ListPostsResponse, error) {
	resp, err := h.postService.List(ctx, dto.ListPostsRequest{
		Limit:  int(req.GetLimit()),
		Offset: int(req.GetOffset()),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "ошибка получения постов: %v", err)
	}

	pbPosts := make([]*blogv1.Post, 0, len(resp.Posts))
	for _, p := range resp.Posts {
		pbPosts = append(pbPosts, postToProto(&p))
	}

	return &blogv1.ListPostsResponse{
		Posts: pbPosts,
		Total: int32(resp.Total), //nolint:gosec
	}, nil
}

func (h *BlogHandler) CreatePost(ctx context.Context, req *blogv1.CreatePostRequest) (*blogv1.CreatePostResponse, error) {
	post, err := h.postService.Create(ctx, dto.CreatePostRequest{
		Title:    req.GetTitle(),
		Content:  req.GetContent(),
		AuthorID: req.GetAuthorId(),
		Status:   req.GetStatus(),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "ошибка создания поста: %v", err)
	}

	return &blogv1.CreatePostResponse{
		Post: postToProto(post),
	}, nil
}

func postToProto(p *entity.Post) *blogv1.Post {
	return &blogv1.Post{
		Id:        p.ID,
		Title:     p.Title,
		Slug:      p.Slug,
		Content:   p.Content,
		AuthorId:  p.AuthorID,
		Status:    p.Status,
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}
}
