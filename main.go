package main

import (
	"article-service/config"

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
	router.Run(":" + config.AppConfig.Port) // listens on 0.0.0.0:8080 by default
}
