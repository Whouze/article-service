package api

import (
	"article-service/internal/dto"
	"article-service/internal/models"
	"article-service/internal/service"
	"context"
	"errors"
	"time"

	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Authorhandler struct {
	service *service.AuthorService
}

func NewAuthorHandler(service *service.AuthorService) *Authorhandler {
	return &Authorhandler{service: service}
}

func (h *Authorhandler) Create(c *gin.Context) {
	var req dto.AuthorBase

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Bantuan AI: menambahkan timeout pada context sebelum request diteruskan ke service.
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.CreateAuthor(ctx, req)
	switch {
	case errors.Is(err, models.ErrInvalidAuthorName):
		c.JSON(http.StatusBadRequest, gin.H{"error": "nama author tidak valid"})
		return
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "request timeout"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan author"})
		return
	default:
		c.JSON(http.StatusCreated, gin.H{
			"message": "Author berhasil dibuat",
			"data":    res,
		})
	}
}

func (h *Authorhandler) List(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid limit parameter",
		})
		return
	}

	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid offset parameter",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.ListAuthors(ctx, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil list Author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "list Author berhasil diambil",
		"data":    res,
	})
}

func (h *Authorhandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	res, err := h.service.GetAuthorByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data Author"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data Author",
		"data":    res,
	})
}
