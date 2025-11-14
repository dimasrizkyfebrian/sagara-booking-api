package service

import (
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/model"

	"github.com/gofiber/fiber/v2"
)

// Definisikan kontrak untuk service autentikasi
type AuthService interface {
	// Menggunakan *fiber.Ctx agar bisa meneruskan context
	Register(ctx *fiber.Ctx, request dto.RegisterRequest) (*model.User, error)
	Login(ctx *fiber.Ctx, request dto.LoginRequest) (string, error)
}