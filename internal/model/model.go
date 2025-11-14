package model

import (
	"time"
)

// User merepresentasikan tabel 'users'
type User struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"-" gorm:"index"`

	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"-"`
	Role     string `json:"role" gorm:"type:varchar(10);default:'user'"`
}

// Field merepresentasikan tabel 'fields' (lapangan)
type Field struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"-" gorm:"index"`

	Name         string  `json:"name"`
	PricePerHour float64 `json:"price_per_hour"`
	Location     string  `json:"location"`
}

// Booking merepresentasikan tabel 'bookings'
type Booking struct {
	ID        uint      `json:"id" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt time.Time `json:"-" gorm:"index"`
	
	UserID     uint      `json:"user_id"`
	FieldID    uint      `json:"field_id"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	TotalPrice float64   `json:"total_price"`
	Status     string    `json:"status" gorm:"type:varchar(20);default:'pending'"`

	// Definisi relasi
	User  User  `gorm:"foreignKey:UserID"`
	Field Field `gorm:"foreignKey:FieldID"`
}