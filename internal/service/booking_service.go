package service

import (
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/model"

	"github.com/gofiber/fiber/v2"
)

// Interface untuk logika bisnis booking
type BookingService interface {
	// Butuh userID dari JWT
	CreateBooking(ctx *fiber.Ctx, userID uint, request dto.CreateBookingRequest) (*model.Booking, error)
	ProcessPayment(ctx *fiber.Ctx, bookingID uint) (*model.Booking, error)
}