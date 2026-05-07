package handler

import (
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type AdminDashboardHandler struct {
	service *service.AdminService
}

func NewAdminDashboardHandler(service *service.AdminService) *AdminDashboardHandler {
	return &AdminDashboardHandler{service: service}
}

func (h *AdminDashboardHandler) Overview(c *gin.Context) {
	data, err := h.service.Dashboard()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}
