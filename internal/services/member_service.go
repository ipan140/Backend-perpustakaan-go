package services

import (
	"library-backend/internal/models"
	"gorm.io/gorm"
)

type MemberService struct {
	DB *gorm.DB
}

func NewMemberService(db *gorm.DB) *MemberService {
	return &MemberService{DB: db}
}

// GET ALL
func (s *MemberService) GetAll() ([]models.Member, error) {
	var members []models.Member
	err := s.DB.Find(&members).Error
	return members, err
}

// CREATE
func (s *MemberService) Create(member *models.Member) (*models.Member, error) {
	err := s.DB.Create(member).Error
	return member, err
}

// UPDATE (id type diperbaiki menjadi uint agar konsisten dengan handler)
func (s *MemberService) Update(id uint, data *models.Member) (*models.Member, error) {
	var member models.Member

	if err := s.DB.First(&member, id).Error; err != nil {
		return nil, err
	}

	member.Name = data.Name
	member.Email = data.Email
	member.Phone = data.Phone

	err := s.DB.Save(&member).Error
	return &member, err
}

// DELETE (gunakan uint agar konsisten)
func (s *MemberService) Delete(id uint) error {
	return s.DB.Delete(&models.Member{}, id).Error
}
