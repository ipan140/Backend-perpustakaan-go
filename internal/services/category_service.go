package services

import (
	"errors"
	"library-backend/internal/models"

	"gorm.io/gorm"
)

type CategoryService struct {
	DB *gorm.DB
}

// Constructor
func NewCategoryService(db *gorm.DB) CategoryService {
	return CategoryService{DB: db}
}

// Get all categories
func (s CategoryService) GetAll() ([]models.Category, error) {
	var categories []models.Category
	if err := s.DB.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

// Create category
func (s CategoryService) Create(req models.Category) (*models.Category, error) {
	if req.Name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	if err := s.DB.Create(&req).Error; err != nil {
		return nil, err
	}
	return &req, nil
}

// Delete category
func (s CategoryService) Delete(id string) error {
	if err := s.DB.Delete(&models.Category{}, id).Error; err != nil {
		return err
	}
	return nil
}
