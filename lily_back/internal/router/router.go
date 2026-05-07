package router

import (
	"os"
	"path/filepath"

	"lily_blog/lily_back/internal/config"
	"lily_blog/lily_back/internal/handler"
	"lily_blog/lily_back/internal/middleware"
	"lily_blog/lily_back/internal/repository"
	"lily_blog/lily_back/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func New(db *gorm.DB, cfg *config.Config) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)

	engine := gin.Default()
	engine.Use(middleware.CORS())
	engine.Static("/img", resolveStaticDir())

	articleRepo := repository.NewArticleRepository(db)
	tagRepo := repository.NewTagRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	siteRepo := repository.NewSiteRepository(db)
	userRepo := repository.NewUserRepository(db)
	visitRepo := repository.NewVisitRepository(db)

	articleService := service.NewArticleService(articleRepo, categoryRepo, tagRepo)
	aiDraftService := service.NewAIDraftService(cfg, siteRepo, articleService)
	siteService := service.NewSiteService(siteRepo, articleRepo, tagRepo, categoryRepo, commentRepo)
	authService := service.NewAuthService(userRepo)
	commentService := service.NewCommentService(commentRepo, articleRepo)
	metaService := service.NewMetaService(categoryRepo, tagRepo)
	adminService := service.NewAdminService(articleRepo, commentRepo, categoryRepo, tagRepo, visitRepo)

	articleHandler := handler.NewArticleHandler(articleService)
	siteHandler := handler.NewSiteHandler(siteService)
	authHandler := handler.NewAuthHandler(authService)
	commentHandler := handler.NewCommentHandler(commentService)
	metaHandler := handler.NewMetaHandler(metaService)
	adminArticleHandler := handler.NewAdminArticleHandler(articleService)
	adminAIHandler := handler.NewAdminAIHandler(aiDraftService)
	adminDashboardHandler := handler.NewAdminDashboardHandler(adminService)
	adminCommentHandler := handler.NewAdminCommentHandler(commentService)
	adminMetaHandler := handler.NewAdminMetaHandler(metaService, adminService)

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := engine.Group("/api")
	api.Use(middleware.TrackVisit(adminService))
	{
		api.GET("/site", siteHandler.Site)
		api.GET("/about", siteHandler.About)
		api.GET("/tags", metaHandler.Tags)
		api.GET("/categories", metaHandler.Categories)
		api.GET("/stats", siteHandler.Stats)

		api.GET("/articles", articleHandler.List)
		api.GET("/articles/archive", articleHandler.Archive)
		api.GET("/articles/calendar", articleHandler.Calendar)
		api.GET("/articles/:id", articleHandler.Detail)
		api.GET("/articles/:id/comments", commentHandler.List)
		api.POST("/articles/:id/comments", commentHandler.Create)

		api.POST("/admin/login", authHandler.Login)
	}

	admin := api.Group("/admin")
	admin.Use(middleware.AuthRequired())
	{
		admin.GET("/dashboard", adminDashboardHandler.Overview)
		admin.GET("/articles", adminArticleHandler.List)
		admin.POST("/articles", adminArticleHandler.Create)
		admin.POST("/articles/ai-draft", adminAIHandler.GenerateDraft)
		admin.PUT("/articles/:id", adminArticleHandler.Update)
		admin.DELETE("/articles/:id", adminArticleHandler.Delete)
		admin.GET("/comments", adminCommentHandler.List)
		admin.PUT("/comments/:id/review", adminCommentHandler.Review)
		admin.GET("/categories", adminMetaHandler.Categories)
		admin.POST("/categories", adminMetaHandler.CreateCategory)
		admin.PUT("/categories/:id", adminMetaHandler.UpdateCategory)
		admin.DELETE("/categories/:id", adminMetaHandler.DeleteCategory)
		admin.GET("/tags", adminMetaHandler.Tags)
		admin.POST("/tags", adminMetaHandler.CreateTag)
		admin.PUT("/tags/:id", adminMetaHandler.UpdateTag)
		admin.DELETE("/tags/:id", adminMetaHandler.DeleteTag)
	}

	return engine
}

func resolveStaticDir() string {
	candidates := []string{
		filepath.Join("internal", "img"),
		filepath.Join("lily_back", "internal", "img"),
		"img",
		filepath.Join("lily_back", "img"),
	}

	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path
		}
	}

	return "img"
}
