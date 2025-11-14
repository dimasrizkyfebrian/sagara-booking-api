package handler

import (
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// AuthHandler memegang dependensi untuk service autentikasi
type AuthHandler struct {
	AuthService service.AuthService
	Validate    *validator.Validate
}

// Constructor untuk AuthHandler
func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
		Validate:    validator.New(),
	}
}

// @Summary Register a new user
// @Description Create a new user account with 'user' role
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "User registration details"
// @Success 201 {object} map[string]interface{} "message, user_id, email"
// @Failure 400 {object} map[string]string "Validation failed or Cannot parse JSON"
// @Failure 409 {object} map[string]string "Email already exists"
// @Router /register [post]
// Handler untuk endpoint POST /register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	// 1. Parse body JSON ke DTO
	var request dto.RegisterRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}

	// 2. Validasi DTO
	if err := h.Validate.Struct(&request); err != nil {
		// Mengembalikan error validasi yang lebih detail
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Validation failed",
			"details": err.Error(),
		})
	}

	// 3. Panggil Service
	user, err := h.AuthService.Register(c, request)
	if err != nil {
		// Service akan mengembalikan error yang sesuai (misal: email sudah ada)
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// 4. Kirim Response Sukses
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
		"user_id": user.ID,
		"email":   user.Email,
	})
}

// @Summary Login a user
// @Description Log in and receive a JWT token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "User login credentials"
// @Success 200 {object} dto.LoginResponse
// @Failure 400 {object} map[string]string "Validation failed or Cannot parse JSON"
// @Failure 401 {object} map[string]string "Invalid email or password"
// @Router /login [post]
// Handler untuk endpoint POST /login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	// 1. Parse body JSON
	var request dto.LoginRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}

	// 2. Validasi DTO
	if err := h.Validate.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Validation failed",
			"details": err.Error(),
		})
	}

	// 3. Panggil Service
	token, err := h.AuthService.Login(c, request)
	if err != nil {
		// Service akan mengembalikan error (misal: password salah)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// 4. Kirim Response Sukses (Token)
	return c.Status(fiber.StatusOK).JSON(dto.LoginResponse{
		Token: token,
	})
}