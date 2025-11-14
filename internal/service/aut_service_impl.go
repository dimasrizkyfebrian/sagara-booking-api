package service

import (
	"errors"
	"log"
	"sagara-booking-api/internal/dto"
	"sagara-booking-api/internal/model"
	"sagara-booking-api/internal/repository"
	"sagara-booking-api/pkg/config"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Implementasi dari AuthService
type authService struct {
	UserRepo repository.UserRepository
	Config   config.Config
}

// Constructor untuk authService
func NewAuthService(userRepo repository.UserRepository, cfg config.Config) AuthService {
	return &authService{
		UserRepo: userRepo,
		Config:   cfg,
	}
}

// Register (Implementasi)
func (s *authService) Register(ctx *fiber.Ctx, request dto.RegisterRequest) (*model.User, error) {
	// 1. Cek apakah email sudah ada
	existingUser, err := s.UserRepo.GetUserByEmail(request.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		// Error database sungguhan
		return nil, errors.New("database error")
	}
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// 2. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// 3. Buat model User baru
	newUser := &model.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: string(hashedPassword),
		Role:     "user", // Default role
	}

	// 4. Simpan ke database
	if err := s.UserRepo.CreateUser(newUser); err != nil {
		return nil, errors.New("failed to create user")
	}

	// 5. Goroutine
	go s.sendWelcomeEmail(newUser.Email)

	return newUser, nil
}

// Fungsi untuk mengirim email selamat datang
func (s *authService) sendWelcomeEmail(email string) {
	// Simulasi tugas berat (misal: koneksi ke SMTP server)
	log.Printf("START: Sending welcome email to %s (simulated 5 seconds)", email)
	time.Sleep(5 * time.Second) // Tunda 5 detik
	log.Printf("FINISH: Welcome email sent to %s", email)
}

// Login (Implementasi)
func (s *authService) Login(ctx *fiber.Ctx, request dto.LoginRequest) (string, error) {
	// 1. Cari user berdasarkan email
	user, err := s.UserRepo.GetUserByEmail(request.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("invalid email or password")
		}
		return "", err // Error database lain
	}

	// 2. Bandingkan password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password))
	if err != nil {
		// Password tidak cocok
		return "", errors.New("invalid email or password")
	}

	// 3. Buat JWT Token
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 72).Unix(), // Token berlaku 3 hari
	}

	// Buat token dengan claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Tanda tangani token dengan JWT_SECRET dari config
	t, err := token.SignedString([]byte(s.Config.JWTSecret))
	if err != nil {
		return "", errors.New("failed to create token")
	}

	return t, nil
}