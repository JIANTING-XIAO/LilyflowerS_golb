package handler

import (
	"errors"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type AdminAIHandler struct {
	service *service.AIDraftService
}

func NewAdminAIHandler(service *service.AIDraftService) *AdminAIHandler {
	return &AdminAIHandler{service: service}
}

func (h *AdminAIHandler) GenerateDraft(c *gin.Context) {
	var req dto.AIDraftGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid ai draft payload")
		return
	}

	userID, _ := c.Get("userID")
	data, err := h.service.GenerateDraft(req, userID.(uint64))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAIConfigMissing):
			response.Error(c, 503, "ai draft service is not configured")
		case errors.Is(err, service.ErrInvalidInput):
			response.Error(c, 400, "invalid ai draft data")
		case errors.Is(err, service.ErrAIProviderFailed):
			response.Error(c, 502, err.Error())
		case errors.Is(err, service.ErrAIResponseInvalid):
			response.Error(c, 502, err.Error())
		default:
			response.Error(c, 500, err.Error())
		}
		return
	}

	response.Success(c, data)
}
