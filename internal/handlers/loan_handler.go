package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"library-backend/internal/models"
	"library-backend/internal/services"
)

type LoanHandler struct {
	Service *services.LoanService
}

func NewLoanHandler(service *services.LoanService) *LoanHandler {
	return &LoanHandler{Service: service}
}

// Get all loans
func (h *LoanHandler) GetAll(c *gin.Context) {
	loans, err := h.Service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, loans)
}

// Borrow book
func (h *LoanHandler) Borrow(c *gin.Context) {
	var req struct {
		BookID   uint `json:"book_id" binding:"required"`
		MemberID uint `json:"member_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body", "details": err.Error()})
		return
	}

	loan := models.Loan{
		BookID:   req.BookID,
		MemberID: req.MemberID,
		Status:   "borrowed",
		LoanDate: time.Now(),
	}

	createdLoan, err := h.Service.Borrow(&loan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdLoan)
}

// Return book
func (h *LoanHandler) ReturnBook(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid loan ID"})
		return
	}

	loan, err := h.Service.ReturnBook(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, loan)
}
