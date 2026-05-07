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

type AdminCommentHandler struct {
	service *service.CommentService
}

func NewAdminCommentHandler(service *service.CommentService) *AdminCommentHandler {
	return &AdminCommentHandler{service: service}
}

func (h *AdminCommentHandler) List(c *gin.Context) {
	articleID, _ := strconv.ParseUint(c.Query("articleId"), 10, 64)
	filter := dto.CommentFilter{
		Page:      utils.NormalizePage(parseIntQuery(c, "page", 1)),
		PageSize:  utils.NormalizePageSize(parseIntQuery(c, "pageSize", 10), 100),
		Status:    c.Query("status"),
		ArticleID: articleID,
	}

	data, err := h.service.AdminList(filter)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminCommentHandler) Review(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid comment id")
		return
	}

	var req dto.ReviewCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid review payload")
		return
	}

	if err := h.service.Review(id, req.Status); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "comment not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid comment status")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"reviewed": true})
}
