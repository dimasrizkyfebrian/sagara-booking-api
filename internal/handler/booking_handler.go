package handler

import (
	"errors"
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/service"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// BookingHandler memegang dependensi untuk service booking
type BookingHandler struct {
	BookingService service.BookingService
	Validate       *validator.Validate
}

// Constructor untuk BookingHandler
func NewBookingHandler(service service.BookingService) *BookingHandler {
	return &BookingHandler{
		BookingService: service,
		Validate:       validator.New(),
	}
}

// Mengambil user_id dari c.Locals("user")
func (h *BookingHandler) extractUserIDFromJWT(c *fiber.Ctx) (uint, error) {
	claims := c.Locals("user")
	if claims == nil {
		return 0, errors.New("no user claims found in context")
	}
	
	tokenData := claims.(*jwt.Token)
	mapClaims := tokenData.Claims.(jwt.MapClaims)

	// 'user_id' (dari service login) adalah float64
	userIDFloat, ok := mapClaims["user_id"].(float64)
	if !ok {
		return 0, errors.New("invalid user_id in token")
	}
	
	return uint(userIDFloat), nil
}

// @Summary Create a new booking
// @Description Create a new booking for a field (User/Admin)
// @Tags Bookings
// @Accept json
// @Produce json
// @Param request body dto.CreateBookingRequest true "Booking details"
// @Success 201 {object} model.Booking
// @Failure 400 {object} map[string]string "Validation failed or Cannot parse JSON"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Field not found"
// @Failure 409 {object} map[string]string "Schedule conflict"
// @Failure 500 {object} map[string]string "Internal server error"
// @Security BearerAuth
// @Router /bookings [post]
// CreateBooking (Handler)
func (h *BookingHandler) CreateBooking(c *fiber.Ctx) error {
	// 1. Ambil UserID dari token
	userID, err := h.extractUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	// 2. Parse DTO
	var req dto.CreateBookingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}
	
	// 3. Validasi DTO
	if err := h.Validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	
	// 4. Panggil Service
	booking, err := h.BookingService.CreateBooking(c, userID, req)
	if err != nil {
		// Cek error spesifik dari service
		if err.Error() == "schedule conflict: field is already booked for this time" {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		if err.Error() == "field not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		// Error umum
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 5. Sukses
	return c.Status(fiber.StatusCreated).JSON(booking)
}

// @Summary Process a mock payment
// @Description Mark a 'pending' booking as 'paid' (User/Admin)
// @Tags Bookings
// @Produce json
// @Param id path int true "Booking ID"
// @Success 200 {object} model.Booking
// @Failure 400 {object} map[string]string "Invalid Booking ID format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Booking not found"
// @Failure 500 {object} map[string]string "Failed to update booking status"
// @Security BearerAuth
// @Router /bookings/{id}/pay [post]
// ProcessPayment (Handler)
func (h *BookingHandler) ProcessPayment(c *fiber.Ctx) error {
	// 1. Ambil BookingID dari URL
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Booking ID format"})
	}

	// 2. Panggil Service
	booking, err := h.BookingService.ProcessPayment(c, uint(id))
	if err != nil {
		if err.Error() == "booking not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// 3. Sukses
	return c.Status(fiber.StatusOK).JSON(booking)
}