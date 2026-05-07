package handler

import (
	"errors"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid login payload")
		return
	}

	data, err := h.service.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrUnauthorized) {
			response.Error(c, 401, "invalid username or password")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}

	response.Success(c, data)
}
