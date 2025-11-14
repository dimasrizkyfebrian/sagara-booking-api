package service

import (
	"errors"
	"log"
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/model"
	"sagara-booking-api/internal/repository"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Implementasi dari BookingService
type bookingService struct {
	BookingRepo repository.BookingRepository
	FieldRepo   repository.FieldRepository
}

// Constructor untuk bookingService
func NewBookingService(bookingRepo repository.BookingRepository, fieldRepo repository.FieldRepository) BookingService {
	return &bookingService{
		BookingRepo: bookingRepo,
		FieldRepo:   fieldRepo,
	}
}

func (s *bookingService) CreateBooking(ctx *fiber.Ctx, userID uint, req dto.CreateBookingRequest) (*model.Booking, error) {
	
	// 1. Cek ketersediaan
	isAvailable, err := s.BookingRepo.CheckAvailability(req.FieldID, req.StartTime, req.EndTime)
	if err != nil {
		return nil, errors.New("database error while checking availability")
	}
	if !isAvailable {
		return nil, errors.New("schedule conflict: field is already booked for this time")
	}

	// 2. Ambil data lapangan (untuk harga)
	field, err := s.FieldRepo.GetByID(req.FieldID)
	if err != nil {
		return nil, errors.New("field not found")
	}

	// 3. Hitung total harga
	duration := req.EndTime.Sub(req.StartTime).Hours()
	if duration <= 0 {
		return nil, errors.New("invalid time range: end time must be after start time")
	}
	totalPrice := duration * field.PricePerHour

	// 4. Buat model booking
	newBooking := &model.Booking{
		UserID:     userID,
		FieldID:    req.FieldID,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		TotalPrice: totalPrice,
		Status:     "pending", // Status default
	}

	// 5. Simpan ke database
	if err := s.BookingRepo.Create(newBooking); err != nil {
		return nil, errors.New("failed to create booking")
	}

	return newBooking, nil
}

// Memproses pembayaran mock
func (s *bookingService) ProcessPayment(ctx *fiber.Ctx, bookingID uint) (*model.Booking, error) {
	// 1. Ambil data booking
	booking, err := s.BookingRepo.GetByID(bookingID)
	if err != nil {
		return nil, errors.New("booking not found")
	}

	// 2. Cek status (Idempotency)
	if booking.Status == "paid" {
		return booking, nil
	}

	// 3. Ubah status
	booking.Status = "paid"

	// 4. Simpan perubahan ke database
	if err := s.BookingRepo.Update(booking); err != nil {
		return nil, errors.New("failed to update booking status")
	}

	// 5. Goroutine
	go s.sendPaymentSuccessEmail(booking)

	return booking, nil
}

// Fungsi untuk mengirim email sukses pembayaran
func (s *bookingService) sendPaymentSuccessEmail(booking *model.Booking) {
	// Simulasi tugas berat (misal: generate PDF invoice & kirim email)
	log.Printf("GOROUTINE: START Sending 'Payment Success' email to %s for booking %d", booking.User.Email, booking.ID)
	time.Sleep(3 * time.Second) // Tunda 3 detik
	log.Printf("GOROUTINE: FINISH Email sent for booking %d", booking.ID)
}