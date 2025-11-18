package services

import (
	"errors"
	"library-backend/internal/models"
	"time"

	"gorm.io/gorm"
)

type LoanService struct {
	DB *gorm.DB
}

func NewLoanService(db *gorm.DB) *LoanService {
	return &LoanService{DB: db}
}

// Borrow a book
func (s *LoanService) Borrow(loan *models.Loan) (*models.Loan, error) {
	var book models.Book

	if err := s.DB.First(&book, loan.BookID).Error; err != nil {
		return nil, errors.New("book not found")
	}

	if book.Stock <= 0 {
		return nil, errors.New("book out of stock")
	}

	// Kurangi stock
	book.Stock -= 1
	if err := s.DB.Save(&book).Error; err != nil {
		return nil, err
	}

	// Set status & loan date
	loan.Status = "borrowed"
	loan.LoanDate = time.Now()
	loan.ReturnDate = time.Time{} // kosong

	if err := s.DB.Create(loan).Error; err != nil {
		return nil, err
	}

	return loan, nil
}

// Return a book
func (s *LoanService) ReturnBook(id uint) (*models.Loan, error) {
	var loan models.Loan
	if err := s.DB.First(&loan, id).Error; err != nil {
		return nil, errors.New("loan not found")
	}

	if loan.Status == "returned" {
		return nil, errors.New("book already returned")
	}

	loan.Status = "returned"
	loan.ReturnDate = time.Now()
	if err := s.DB.Save(&loan).Error; err != nil {
		return nil, err
	}

	// Update book stock
	var book models.Book
	if err := s.DB.First(&book, loan.BookID).Error; err == nil {
		book.Stock += 1
		s.DB.Save(&book)
	}

	return &loan, nil
}

// Get all loans
func (s *LoanService) GetAll() ([]models.Loan, error) {
	var loans []models.Loan
	if err := s.DB.Find(&loans).Error; err != nil {
		return nil, err
	}
	return loans, nil
}
