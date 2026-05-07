package handler

import (
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type SiteHandler struct {
	service *service.SiteService
}

func NewSiteHandler(service *service.SiteService) *SiteHandler {
	return &SiteHandler{service: service}
}

func (h *SiteHandler) Site(c *gin.Context) {
	data, err := h.service.GetSiteProfile()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *SiteHandler) About(c *gin.Context) {
	data, err := h.service.GetAbout()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *SiteHandler) Tags(c *gin.Context) {
	data, err := h.service.Tags()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *SiteHandler) Stats(c *gin.Context) {
	data, err := h.service.Stats()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}
