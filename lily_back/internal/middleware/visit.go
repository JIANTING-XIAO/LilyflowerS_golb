package middleware

import (
	"strings"

	"lily_blog/lily_back/internal/service"

	"github.com/gin-gonic/gin"
)

func TrackVisit(adminService *service.AdminService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if c.Request == nil || adminService == nil {
			return
		}
		if strings.HasPrefix(c.Request.URL.Path, "/api/admin") {
			return
		}
		if strings.HasPrefix(c.Request.URL.Path, "/health") || strings.HasPrefix(c.Request.URL.Path, "/img/") {
			return
		}

		adminService.TrackVisit(c.ClientIP(), c.Request.URL.Path, c.Request.Method, c.Request.UserAgent())
	}
}
