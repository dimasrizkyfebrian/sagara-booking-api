package repository

import (
	"sagara-booking-api/internal/model"

	"gorm.io/gorm"
)

// Interface untuk operasi database user
type UserRepository interface {
	CreateUser(user *model.User) error
	GetUserByEmail(email string) (*model.User, error)
}

// Implementasi konkret dari UserRepository
type userRepository struct {
	db *gorm.DB
}

// Constructor untuk userRepository
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

// Menyimpan user baru ke database
func (r *userRepository) CreateUser(user *model.User) error {
	result := r.db.Create(user)
	return result.Error
}

// Mencari user berdasarkan email
func (r *userRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	result := r.db.Where("email = ?", email).First(&user)
	
	if result.Error != nil {
		return nil, result.Error
	}
	
	return &user, nil
}