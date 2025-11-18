package services

import (
    "library-backend/internal/models"
    "gorm.io/gorm"
)

type AuthorService struct {
    DB *gorm.DB
}

func NewAuthorService(db *gorm.DB) *AuthorService {
    return &AuthorService{DB: db}
}

func (s *AuthorService) GetAll() ([]models.Author, error) {
    var authors []models.Author
    err := s.DB.Find(&authors).Error
    return authors, err
}

func (s *AuthorService) Create(author *models.Author) (*models.Author, error) {
    err := s.DB.Create(author).Error
    return author, err
}

func (s *AuthorService) Delete(id uint) error {
    return s.DB.Delete(&models.Author{}, id).Error
}
