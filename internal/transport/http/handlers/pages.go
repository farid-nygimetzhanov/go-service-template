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

type PagesHandler struct {
	service domain.PageServiceInterface
}

func NewPagesHandler(service domain.PageServiceInterface) *PagesHandler {
	return &PagesHandler{
		service: service,
	}
}

// Create
// @Summary Создание страницы
// @Tags Pages
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePageRequest true "Данные для создания страницы"
// @Success 201 {object} dto.GetPageResponse
// @Failure 400 {object} errlib.AppError
// @Failure 401 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/pages [post]
func (h *PagesHandler) Create(c *httpserverwrapper.Context) error {
	var req dto.CreatePageRequest

	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		return errlib.NewBadRequestError("некорректный формат запроса", err)
	}

	page, err := h.service.Create(c.Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, page)
}

// GetByID
// @Summary Получение страницы по ID
// @Tags Pages
// @Produce json
// @Param id path int true "ID страницы"
// @Success 200 {object} dto.GetPageResponse
// @Failure 400 {object} errlib.AppError
// @Failure 404 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/pages/{id} [get]
func (h *PagesHandler) GetByID(c *httpserverwrapper.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный ID", err)
	}

	page, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, page)
}

// List
// @Summary Получение списка страниц
// @Tags Pages
// @Produce json
// @Param limit query int false "Размер страницы" default(20)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} dto.ListPagesResponse
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/pages [get]
func (h *PagesHandler) List(c *httpserverwrapper.Context) error {
	limit := c.QueryIntDefault("limit", 20)
	offset := c.QueryIntDefault("offset", 0)

	result, err := h.service.List(c.Context(), dto.ListPagesRequest{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, result)
}

// Update
// @Summary Обновление страницы
// @Tags Pages
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID страницы"
// @Param request body dto.UpdatePageRequest true "Данные для обновления страницы"
// @Success 200 {object} dto.GetPageResponse
// @Failure 400 {object} errlib.AppError
// @Failure 401 {object} errlib.AppError
// @Failure 404 {object} errlib.AppError
// @Failure 500 {object} errlib.AppError
// @Router /api/v1/pages/{id} [put]
func (h *PagesHandler) Update(c *httpserverwrapper.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return errlib.NewBadRequestError("некорректный ID", err)
	}

	var req dto.UpdatePageRequest

	err = json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		return errlib.NewBadRequestError("некорректный формат запроса", err)
	}

	req.ID = id

	page, err := h.service.Update(c.Context(), req)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, page)
}
