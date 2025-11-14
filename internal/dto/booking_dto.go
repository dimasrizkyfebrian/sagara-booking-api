package dto

import "time"

// DTO untuk membuat booking
type CreateBookingRequest struct {
	FieldID   uint      `json:"field_id" validate:"required"`
	StartTime time.Time `json:"start_time" validate:"required"`
	EndTime   time.Time `json:"end_time" validate:"required,gtfield=StartTime"` 
	// 'gtfield' memastikan end_time > start_time
}