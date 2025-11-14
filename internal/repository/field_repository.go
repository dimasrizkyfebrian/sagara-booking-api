package repository

import (
	"sagara-booking-api/internal/model"

	"gorm.io/gorm"
)

// Interface untuk operasi database lapangan
type FieldRepository interface {
	Create(field *model.Field) error
	GetAll() ([]model.Field, error)
	GetByID(id uint) (*model.Field, error)
	Update(field *model.Field) error
	Delete(id uint) error
}

// fieldRepository adalah implementasi
type fieldRepository struct {
	db *gorm.DB
}

// NewFieldRepository adalah constructor
func NewFieldRepository(db *gorm.DB) FieldRepository {
	return &fieldRepository{db: db}
}

func (r *fieldRepository) Create(field *model.Field) error {
	return r.db.Create(field).Error
}

func (r *fieldRepository) GetAll() ([]model.Field, error) {
	var fields []model.Field
	err := r.db.Find(&fields).Error
	return fields, err
}

func (r *fieldRepository) GetByID(id uint) (*model.Field, error) {
	var field model.Field
	err := r.db.First(&field, id).Error
	return &field, err
}

func (r *fieldRepository) Update(field *model.Field) error {
	// 'Updates' hanya akan mengupdate field yang tidak kosong (zero-value)
	return r.db.Model(field).Updates(field).Error
}

func (r *fieldRepository) Delete(id uint) error {
	return r.db.Delete(&model.Field{}, id).Error
}