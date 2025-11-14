package service

import (
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/model"

	"github.com/gofiber/fiber/v2"
)

// Interface untuk logika bisnis lapangan
type FieldService interface {
	Create(ctx *fiber.Ctx, request dto.CreateFieldRequest) (*model.Field, error)
	GetAll(ctx *fiber.Ctx) ([]model.Field, error)
	GetByID(ctx *fiber.Ctx, id uint) (*model.Field, error)
	Update(ctx *fiber.Ctx, id uint, request dto.UpdateFieldRequest) (*model.Field, error)
	Delete(ctx *fiber.Ctx, id uint) error
}