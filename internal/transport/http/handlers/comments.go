package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go-service-template/internal/domain"
	"go-service-template/internal/domain/dto"
	"go-service-template/pkg/errlib"
	"go-service-template/pkg/httpserverwrapper"
)

type CommentsHandler struct {
	service domain.CommentServiceInterface
}

func NewCommentsHandler(service domain.CommentServiceInterface) *CommentsHandler {
	return &CommentsHandler{
		service: service,
	}
}

// Create
// @Summary Создание комментария к посту
// @Tags Comments
// @Accept json
// @Produce json
// @Param postID path int true "ID поста"
// @Param request body dto.CreateCommentRequest true "Данные для создания комментария"
// @Success 201 {object} dto.GetCommentResponse
// @Failure 400 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts/{postID}/comments [post]
func (h *CommentsHandler) Create(c *httpserverwrapper.Context) error {
	postID, err := strconv.ParseInt(c.Param("postID"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный postID", err)
	}

	var req dto.CreateCommentRequest

	err = json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		return errlib.NewBadRequestError("некорректный формат запроса", err)
	}

	req.PostID = postID

	comment, err := h.service.Create(c.Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, comment)
}

// ListByPostID
// @Summary Получение комментариев к посту
// @Tags Comments
// @Produce json
// @Param postID path int true "ID поста"
// @Param limit query int false "Размер страницы" default(20)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} dto.ListCommentsResponse
// @Failure 400 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts/{postID}/comments [get]
func (h *CommentsHandler) ListByPostID(c *httpserverwrapper.Context) error {
	postID, err := strconv.ParseInt(c.Param("postID"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный postID", err)
	}

	limit := c.QueryIntDefault("limit", 20)
	offset := c.QueryIntDefault("offset", 0)

	result, err := h.service.ListByPostID(c.Context(), dto.ListCommentsRequest{
		PostID: postID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

// Delete
// @Summary Удаление комментария
// @Tags Comments
// @Security BearerAuth
// @Param id path int true "ID комментария"
// @Success 204
// @Failure 400 {object} errlib.AppError
// @Failure 401 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/comments/{id} [delete]
func (h *CommentsHandler) Delete(c *httpserverwrapper.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный ID", err)
	}

	err = h.service.Delete(c.Context(), id)
	if err != nil {
		return err
	}

	return c.NoContent()
}
