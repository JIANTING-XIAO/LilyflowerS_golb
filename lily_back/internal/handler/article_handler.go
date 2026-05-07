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

type ArticleHandler struct {
	service *service.ArticleService
}

func NewArticleHandler(service *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{service: service}
}

func (h *ArticleHandler) List(c *gin.Context) {
	filter := dto.ArticleFilter{
		Page:     utils.NormalizePage(parseIntQuery(c, "page", 1)),
		PageSize: utils.NormalizePageSize(parseIntQuery(c, "pageSize", 3), 50),
		Query:    c.Query("q"),
		Category: c.Query("category"),
		Tag:      c.Query("tag"),
	}

	data, err := h.service.List(filter)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *ArticleHandler) Detail(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid article id")
		return
	}

	data, err := h.service.Detail(id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "article not found")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, data)
}

func (h *ArticleHandler) Archive(c *gin.Context) {
	data, err := h.service.Archive()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *ArticleHandler) Calendar(c *gin.Context) {
	year := parseIntQuery(c, "year", 0)
	month := parseIntQuery(c, "month", 0)
	if year <= 0 || month <= 0 || month > 12 {
		response.Error(c, 400, "year and month are required")
		return
	}

	data, err := h.service.Calendar(year, month)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func parseIntQuery(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}
