package routes

import (
	"library-backend/internal/handlers"
	"library-backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RegisterRoutes menerima *gorm.DB agar service dapat memakai database
func RegisterRoutes(r *gin.Engine, db *gorm.DB) {

	// Service (menggunakan db dari parameter)
	bookService := services.NewBookService(db)
	memberService := services.NewMemberService(db)
	loanService := services.NewLoanService(db)

	// Handler (menggunakan service hasil di atas)
	bookH := handlers.NewBookHandler(bookService)
	memberH := handlers.NewMemberHandler(memberService)
	loanH := handlers.NewLoanHandler(loanService)

	api := r.Group("/api")

	// Book Routes
	api.GET("/books", bookH.GetAll)
	api.POST("/books", bookH.Create)
	api.PUT("/books/:id", bookH.Update)
	api.DELETE("/books/:id", bookH.Delete)

	// Member Routes
	api.GET("/members", memberH.GetAll)
	api.POST("/members", memberH.Create)
	api.PUT("/members/:id", memberH.Update)
	api.DELETE("/members/:id", memberH.Delete)

	// Loan Routes
	api.POST("/loans/borrow", loanH.Borrow)
	api.PUT("/loans/return/:id", loanH.ReturnBook)
}
