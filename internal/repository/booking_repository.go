package repository

import (
	"sagara-booking-api/internal/model"
	"time"

	"gorm.io/gorm"
)

// Interface untuk operasi database booking
type BookingRepository interface {
	// Cek apakah ada booking yang tumpang tindih
	CheckAvailability(fieldID uint, startTime, endTime time.Time) (bool, error)
	Create(booking *model.Booking) error
	GetByID(id uint) (*model.Booking, error)
	Update(booking *model.Booking) error
}

// --- IMPLEMENTASI ---

type bookingRepository struct {
	db *gorm.DB
}

// Constructor untuk bookingRepository
func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepository{db: db}
}

// Logika inti anti-bentrok
func (r *bookingRepository) CheckAvailability(fieldID uint, startTime, endTime time.Time) (bool, error) {
	var count int64
	
	err := r.db.Model(&model.Booking{}).
		Where("field_id = ?", fieldID).
		Where("start_time < ? AND end_time > ?", endTime, startTime).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	// Jika count > 0, berarti ada yang bentrok. Ketersediaan = false
	return count == 0, nil
}

// Menyimpan booking baru
func (r *bookingRepository) Create(booking *model.Booking) error {
	return r.db.Create(booking).Error
}

// GetByID mengambil satu booking berdasarkan ID
func (r *bookingRepository) GetByID(id uint) (*model.Booking, error) {
	var booking model.Booking
	// Menggunakan preload untuk mengambil data User dan Field sekaligus
	err := r.db.Preload("User").Preload("Field").First(&booking, id).Error
	return &booking, err
}

// Memperbarui data booking
func (r *bookingRepository) Update(booking *model.Booking) error {
	return r.db.Save(booking).Error
}