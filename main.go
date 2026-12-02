package main

import (
	"article-service/config"
	"article-service/internal/api"
	"article-service/internal/repository"
	"article-service/internal/service"

	"github.com/gin-gonic/gin"
)

func init() {
	// Load env var ke struct Config
	config.Settings()
	// Koneksi ke database
	config.Connection()
}

func main() {
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	AuthorRepo := repository.NewAuthorRepository(config.DB)
	ArticleRepo := repository.NewArticleRepository(config.DB)

	AuthorService := service.NewAuthorService(AuthorRepo)
	ArticleService := service.NewArticleService(ArticleRepo)

	AuthorHandler := api.NewAuthorHandler(AuthorService)
	ArticleHandler := api.NewArticleHandler(ArticleService)

	authorGroup := router.Group("/api/author")
	{
		authorGroup.POST("", AuthorHandler.Create)
		authorGroup.GET("", AuthorHandler.List)
		authorGroup.GET("/:id", AuthorHandler.GetByID)
	}

	articlesGroup := router.Group("/api/artricle")
	{
		articlesGroup.POST("", ArticleHandler.Create)
		articlesGroup.GET("", ArticleHandler.List)
		articlesGroup.GET("/:id", ArticleHandler.GetByID)
		articlesGroup.POST("/:id", ArticleHandler.Update)
	}

	router.Run(":" + config.AppConfig.Port) // listens on 0.0.0.0:8080 by default
}
