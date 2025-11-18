package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"library-backend/internal/models"
	"library-backend/internal/services"
)

// Gunakan pointer ke service
type AuthorHandler struct {
	Service *services.AuthorService
}

// Constructor
func NewAuthorHandler(service *services.AuthorService) *AuthorHandler {
	return &AuthorHandler{Service: service}
}

// GET /authors
func (h *AuthorHandler) GetAll(c *gin.Context) {
	authors, err := h.Service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch authors: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": authors,
	})
}

// POST /authors
func (h *AuthorHandler) Create(c *gin.Context) {
	var req models.Author

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON: " + err.Error(),
		})
		return
	}

	// Validasi minimal
	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Name is required",
		})
		return
	}

	author, err := h.Service.Create(&req) // pass pointer jika service menerima *Author
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create author: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"data": author,
	})
}

// DELETE /authors/:id
func (h *AuthorHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")

	// Convert string ID → uint
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ID",
		})
		return
	}

	err = h.Service.Delete(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete author: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Author deleted successfully",
	})
}
