package handler

import (
	"errors"
	"strconv"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"
	"lily_blog/lily_back/tools/utils"

	"github.com/gin-gonic/gin"
)

type AdminArticleHandler struct {
	service *service.ArticleService
}

func NewAdminArticleHandler(service *service.ArticleService) *AdminArticleHandler {
	return &AdminArticleHandler{service: service}
}

func (h *AdminArticleHandler) List(c *gin.Context) {
	filter := dto.ArticleFilter{
		Page:     utils.NormalizePage(parseIntQuery(c, "page", 1)),
		PageSize: utils.NormalizePageSize(parseIntQuery(c, "pageSize", 10), 100),
		Query:    c.Query("q"),
		Status:   c.Query("status"),
	}
	data, err := h.service.AdminList(filter)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminArticleHandler) Create(c *gin.Context) {
	var req dto.SaveArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid article payload")
		return
	}

	userID, _ := c.Get("userID")
	data, err := h.service.Create(req, userID.(uint64))
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid article data")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminArticleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid article id")
		return
	}

	var req dto.SaveArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid article payload")
		return
	}

	data, err := h.service.Update(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "article not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid article data")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminArticleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid article id")
		return
	}

	if err := h.service.Delete(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "article not found")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
