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

type PostsHandler struct {
	service domain.PostServiceInterface
}

func NewPostsHandler(service domain.PostServiceInterface) *PostsHandler {
	return &PostsHandler{
		service: service,
	}
}

// Create
// @Summary Создание поста
// @Tags Posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePostRequest true "Данные для создания поста"
// @Success 201 {object} dto.GetPostResponse
// @Failure 400 {object} errlib.AppError
// @Failure 401 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts [post]
func (h *PostsHandler) Create(c *httpserverwrapper.Context) error {
	var req dto.CreatePostRequest

	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		return errlib.NewBadRequestError("некорректный формат запроса", err)
	}

	post, err := h.service.Create(c.Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, post)
}

// GetByID
// @Summary Получение поста по ID
// @Tags Posts
// @Produce json
// @Param id path int true "ID поста"
// @Success 200 {object} dto.GetPostResponse
// @Failure 400 {object} errlib.AppError
// @Failure 404 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts/{id} [get]
func (h *PostsHandler) GetByID(c *httpserverwrapper.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный ID", err)
	}

	post, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, post)
}

// List
// @Summary Получение списка постов
// @Tags Posts
// @Produce json
// @Param limit query int false "Размер страницы" default(20)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} dto.ListPostsResponse
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts [get]
func (h *PostsHandler) List(c *httpserverwrapper.Context) error {
	limit := c.QueryIntDefault("limit", 20)
	offset := c.QueryIntDefault("offset", 0)

	result, err := h.service.List(c.Context(), dto.ListPostsRequest{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

// Update
// @Summary Обновление поста
// @Tags Posts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID поста"
// @Param request body dto.UpdatePostRequest true "Данные для обновления поста"
// @Success 200 {object} dto.GetPostResponse
// @Failure 400 {object} errlib.AppError
// @Failure 401 {object} errlib.AppError
// @Failure 404 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts/{id} [put]
func (h *PostsHandler) Update(c *httpserverwrapper.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный ID", err)
	}

	var req dto.UpdatePostRequest

	err = json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		return errlib.NewBadRequestError("некорректный формат запроса", err)
	}

	req.ID = id

	post, err := h.service.Update(c.Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, post)
}

// Delete
// @Summary Удаление поста
// @Tags Posts
// @Security BearerAuth
// @Param id path int true "ID поста"
// @Success 204
// @Failure 400 {object} errlib.AppError
// @Failure 401 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/posts/{id} [delete]
func (h *PostsHandler) Delete(c *httpserverwrapper.Context) error {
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
