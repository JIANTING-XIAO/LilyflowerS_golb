package handler

import (
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type MetaHandler struct {
	service *service.MetaService
}

func NewMetaHandler(service *service.MetaService) *MetaHandler {
	return &MetaHandler{service: service}
}

func (h *MetaHandler) Categories(c *gin.Context) {
	data, err := h.service.Categories()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *MetaHandler) Tags(c *gin.Context) {
	data, err := h.service.Tags()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}
