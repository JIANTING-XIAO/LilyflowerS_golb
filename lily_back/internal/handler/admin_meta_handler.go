package handler

import (
	"errors"
	"strconv"

	"lily_blog/lily_back/internal/dto"
	"lily_blog/lily_back/internal/service"
	"lily_blog/lily_back/tools/response"

	"github.com/gin-gonic/gin"
)

type AdminMetaHandler struct {
	metaService  *service.MetaService
	adminService *service.AdminService
}

func NewAdminMetaHandler(metaService *service.MetaService, adminService *service.AdminService) *AdminMetaHandler {
	return &AdminMetaHandler{metaService: metaService, adminService: adminService}
}

func (h *AdminMetaHandler) Categories(c *gin.Context) {
	data, err := h.metaService.Categories()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminMetaHandler) CreateCategory(c *gin.Context) {
	var req dto.SaveCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid category payload")
		return
	}
	data, err := h.adminService.CreateCategory(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid category data")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminMetaHandler) UpdateCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid category id")
		return
	}
	var req dto.SaveCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid category payload")
		return
	}
	data, err := h.adminService.UpdateCategory(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "category not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid category data")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminMetaHandler) DeleteCategory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid category id")
		return
	}
	if err := h.adminService.DeleteCategory(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "category not found")
			return
		}
		if errors.Is(err, service.ErrConflict) {
			response.Error(c, 409, "category is still used by articles")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *AdminMetaHandler) Tags(c *gin.Context) {
	data, err := h.metaService.Tags()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminMetaHandler) CreateTag(c *gin.Context) {
	var req dto.SaveTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid tag payload")
		return
	}
	data, err := h.adminService.CreateTag(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid tag data")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminMetaHandler) UpdateTag(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid tag id")
		return
	}
	var req dto.SaveTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "invalid tag payload")
		return
	}
	data, err := h.adminService.UpdateTag(id, req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "tag not found")
			return
		}
		if errors.Is(err, service.ErrInvalidInput) {
			response.Error(c, 400, "invalid tag data")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, data)
}

func (h *AdminMetaHandler) DeleteTag(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, 400, "invalid tag id")
		return
	}
	if err := h.adminService.DeleteTag(id); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.Error(c, 404, "tag not found")
			return
		}
		if errors.Is(err, service.ErrConflict) {
			response.Error(c, 409, "tag is still used by articles")
			return
		}
		response.Error(c, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
