package api

import (
	"article-service/internal/dto"
	"article-service/internal/models"
	"article-service/internal/service"
	"context"
	"errors"
	"time"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Articlehandler struct {
	service *service.ArticleService
}

func NewArticleHandler(service *service.ArticleService) *Articlehandler {
	return &Articlehandler{service: service}
}

func (h *Articlehandler) Create(c *gin.Context) {
	var req dto.CreateArticleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.CreateArticle(ctx, req)
	switch {
	case errors.Is(err, models.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Inputan tidak valid"})
		return
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "request timeout"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan article"})
		return
	default:
		c.JSON(http.StatusCreated, gin.H{
			"message": "Article berhasil dibuat",
			"data":    res,
		})
	}
}

func (h *Articlehandler) List(c *gin.Context) {
	var req dto.ListArticlesRequest

	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.ListArticles(ctx, req)
	switch {
	case errors.Is(err, models.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Inputan tidak valid"})
		return
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "request timeout"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil artikel"})
		return
	default:
		c.JSON(http.StatusCreated, gin.H{
			"message": "Article list berhasil diambil",
			"data":    res,
		})
	}

}

func (h *Articlehandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.GetArticleByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data Article"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data Article",
		"data":    res,
	})
}

func (h *Articlehandler) Update(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	var req dto.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.UpdateArticle(ctx, id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data Article"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil memperbarui data Article",
		"data":    res,
	})
}
