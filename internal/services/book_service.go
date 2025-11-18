package services

import (
	"library-backend/internal/models"
	"gorm.io/gorm"
)

type BookService struct {
	DB *gorm.DB
}

func NewBookService(db *gorm.DB) *BookService {
	return &BookService{DB: db}
}

func (s *BookService) GetAll() ([]models.Book, error) {
	var books []models.Book
	err := s.DB.Find(&books).Error
	return books, err
}

func (s *BookService) GetByID(id string) (*models.Book, error) {
	var book models.Book
	err := s.DB.First(&book, id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (s *BookService) Create(book *models.Book) (*models.Book, error) {
	err := s.DB.Create(book).Error
	return book, err
}

func (s *BookService) Update(id string, data *models.Book) (*models.Book, error) {
	var book models.Book

	// Cari buku
	if err := s.DB.First(&book, id).Error; err != nil {
		return nil, err
	}

	// Update field sesuai model baru
	book.Title = data.Title
	book.AuthorID = data.AuthorID
	book.CategoryID = data.CategoryID
	book.Stock = data.Stock

	// Simpan
	err := s.DB.Save(&book).Error
	return &book, err
}

func (s *BookService) Delete(id string) error {
	return s.DB.Delete(&models.Book{}, id).Error
}
