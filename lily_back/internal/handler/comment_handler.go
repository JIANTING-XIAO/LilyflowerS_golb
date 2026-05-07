package handler

import (
	"errors"
	"strconv"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type CommentHandler struct {
	service *service.CommentService
}

func NewCommentHandler(service *service.CommentService) *CommentHandler {
	return &CommentHandler{service: service}
}

func (h *CommentHandler) List(c *gin.Context) {
	articleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid article id")
		return
	}

	data, err := h.service.ListByArticleID(articleID)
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

func (h *CommentHandler) Create(c *gin.Context) {
	articleID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid article id")
		return
	}

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid comment payload")
		return
	}

	data, err := h.service.Create(articleID, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "article not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "comment not allowed")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}
