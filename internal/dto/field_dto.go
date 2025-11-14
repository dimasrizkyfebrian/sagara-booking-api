package dto

// DTO untuk membuat lapangan
type CreateFieldRequest struct {
	Name         string  `json:"name" validate:"required"`
	PricePerHour float64 `json:"price_per_hour" validate:"required,gt=0"`
	Location     string  `json:"location" validate:"required"`
}

// DTO untuk update lapangan
type UpdateFieldRequest struct {
	Name         string  `json:"name,omitempty"`
	PricePerHour float64 `json:"price_per_hour,omitempty"`
	Location     string  `json:"location,omitempty"`
}