package service

import (
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/model"
	"sagara-booking-api/internal/repository"

	"github.com/gofiber/fiber/v2"
)

// Implementasi dari FieldService
type fieldService struct {
	FieldRepo repository.FieldRepository
}

// Constructor untuk fieldService
func NewFieldService(repo repository.FieldRepository) FieldService {
	return &fieldService{FieldRepo: repo}
}

func (s *fieldService) Create(ctx *fiber.Ctx, req dto.CreateFieldRequest) (*model.Field, error) {
	field := &model.Field{
		Name:         req.Name,
		PricePerHour: req.PricePerHour,
		Location:     req.Location,
	}
	err := s.FieldRepo.Create(field)
	return field, err
}

func (s *fieldService) GetAll(ctx *fiber.Ctx) ([]model.Field, error) {
	return s.FieldRepo.GetAll()
}

func (s *fieldService) GetByID(ctx *fiber.Ctx, id uint) (*model.Field, error) {
	return s.FieldRepo.GetByID(id)
}

func (s *fieldService) Update(ctx *fiber.Ctx, id uint, req dto.UpdateFieldRequest) (*model.Field, error) {
	// 1. Cek dulu apakah ada
	field, err := s.FieldRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 2. Map DTO ke model (hanya field yang diisi)
	if req.Name != "" {
		field.Name = req.Name
	}
	if req.Location != "" {
		field.Location = req.Location
	}
	if req.PricePerHour > 0 {
		field.PricePerHour = req.PricePerHour
	}
	
	err = s.FieldRepo.Update(field)
	return field, err
}

func (s *fieldService) Delete(ctx *fiber.Ctx, id uint) error {
	return s.FieldRepo.Delete(id)
}