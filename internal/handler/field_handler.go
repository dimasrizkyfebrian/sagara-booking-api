package handler

import (
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/service"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// FieldHandler memegang dependensi untuk service lapangan
type FieldHandler struct {
	FieldService service.FieldService
	Validate     *validator.Validate
}

// Constructor untuk FieldHandler
func NewFieldHandler(service service.FieldService) *FieldHandler {
	return &FieldHandler{
		FieldService: service,
		Validate:     validator.New(),
	}
}

// @Summary Create a new field
// @Description Add a new sports field (Admin only)
// @Tags Fields
// @Accept json
// @Produce json
// @Param request body dto.CreateFieldRequest true "Field details"
// @Success 201 {object} model.Field
// @Failure 400 {object} map[string]string "Validation failed or Cannot parse JSON"
// @Failure 401 {object} map[string]string "Unauthorized: Invalid or expired token"
// @Failure 403 {object} map[string]string "Forbidden: Admin access required"
// @Failure 500 {object} map[string]string "Failed to create field"
// @Security BearerAuth
// @Router /fields [post]
// CreateField (Handler)
func (h *FieldHandler) CreateField(c *fiber.Ctx) error {
	var req dto.CreateFieldRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}
	if err := h.Validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	field, err := h.FieldService.Create(c, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create field"})
	}
	return c.Status(fiber.StatusCreated).JSON(field)
}

// @Summary Get all fields
// @Description Retrieve a list of all available fields
// @Tags Fields
// @Produce json
// @Success 200 {array} model.Field
// @Failure 500 {object} map[string]string "Failed to get fields"
// @Router /fields [get]
// GetAllFields (Handler)
func (h *FieldHandler) GetAllFields(c *fiber.Ctx) error {
	fields, err := h.FieldService.GetAll(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get fields"})
	}
	return c.Status(fiber.StatusOK).JSON(fields)
}

// parseID adalah helper untuk mengambil ID dari URL params
func (h *FieldHandler) parseID(c *fiber.Ctx) (uint, error) {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// @Summary Get field by ID
// @Description Retrieve details of a specific field by its ID
// @Tags Fields
// @Produce json
// @Param id path int true "Field ID"
// @Success 200 {object} model.Field
// @Failure 400 {object} map[string]string "Invalid ID format"
// @Failure 404 {object} map[string]string "Field not found"
// @Failure 500 {object} map[string]string "Database error"
// @Router /fields/{id} [get]
// GetFieldByID (Handler)
func (h *FieldHandler) GetFieldByID(c *fiber.Ctx) error {
	id, err := h.parseID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}
	
	field, err := h.FieldService.GetByID(c, id)
	if err == gorm.ErrRecordNotFound {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Field not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
	}
	return c.Status(fiber.StatusOK).JSON(field)
}

// @Summary Update a field
// @Description Update details of a specific field (Admin only)
// @Tags Fields
// @Accept json
// @Produce json
// @Param id path int true "Field ID"
// @Param request body dto.UpdateFieldRequest true "Field update details (optional fields)"
// @Success 200 {object} model.Field
// @Failure 400 {object} map[string]string "Invalid ID format or Cannot parse JSON"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden: Admin access required"
// @Failure 404 {object} map[string]string "Field not found"
// @Failure 500 {object} map[string]string "Failed to update field"
// @Security BearerAuth
// @Router /fields/{id} [put]
// UpdateField (Handler)
func (h *FieldHandler) UpdateField(c *fiber.Ctx) error {
	id, err := h.parseID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}
	
	var req dto.UpdateFieldRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}
	
	field, err := h.FieldService.Update(c, id, req)
	if err == gorm.ErrRecordNotFound {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Field not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update field"})
	}
	return c.Status(fiber.StatusOK).JSON(field)
}

// @Summary Delete a field
// @Description Delete a specific field (Admin only)
// @Tags Fields
// @Produce json
// @Param id path int true "Field ID"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Invalid ID format"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 403 {object} map[string]string "Forbidden: Admin access required"
// @Failure 500 {object} map[string]string "Failed to delete field"
// @Security BearerAuth
// @Router /fields/{id} [delete]
// DeleteField (Handler)
func (h *FieldHandler) DeleteField(c *fiber.Ctx) error {
	id, err := h.parseID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}
	
	err = h.FieldService.Delete(c, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete field"})
	}
	return c.SendStatus(fiber.StatusNoContent) // 204 No Content
}