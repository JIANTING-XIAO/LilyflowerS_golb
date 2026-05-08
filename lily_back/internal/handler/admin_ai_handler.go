package handler

import (
	"errors"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type AdminAIHandler struct {
	service *service.AIService
}

func NewAdminAIHandler(service *service.AIService) *AdminAIHandler {
	return &AdminAIHandler{service: service}
}

func (h *AdminAIHandler) GenerateArticle(c *gin.Context) {
	var req dto.GenerateArticleDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid ai draft payload")
		return
	}

	data, err := h.service.GenerateArticleDraft(req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAIUnavailable):
			response.Error(c, 503, "ai service is not configured")
		case errors.Is(err, service.ErrInvalidInput):
			response.Error(c, 400, "invalid ai draft request")
		default:
			response.Error(c, 500, err.Error())
		}
		return
	}

	response.Success(c, data)
}
