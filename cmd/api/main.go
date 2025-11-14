package main

import (
	"log"
	_ "sagara-booking-api/docs"
	"sagara-booking-api/internal/handler"
	"sagara-booking-api/internal/repository"
	"sagara-booking-api/internal/routes"
	"sagara-booking-api/internal/service"
	"sagara-booking-api/pkg/config"
	"sagara-booking-api/pkg/database"

	"github.com/gofiber/fiber/v2"
)

// @title           Sagara Booking API
// @version         1.0
// @description     This is a Take Home Test API for Sagara Tech.
// @contact.name    Dimas Rizky Febrian
// @contact.email   dimasrfebrian@gmail.com
// @BasePath        /api/v1
// @securityDefinitions.apiKey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	database.ConnectDB(cfg)
	db := database.DB 

	app := fiber.New()
	
	// --- Auth ---
	userRepository := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepository, cfg)
	authHandler := handler.NewAuthHandler(authService)

	// --- Field ---
	fieldRepository := repository.NewFieldRepository(db)
	fieldService := service.NewFieldService(fieldRepository)
	fieldHandler := handler.NewFieldHandler(fieldService)

	// --- Booking ---
	bookingRepository := repository.NewBookingRepository(db)
	bookingService := service.NewBookingService(bookingRepository, fieldRepository) 
	bookingHandler := handler.NewBookingHandler(bookingService)

	// Setup Rute
	routes.SetupRoutes(app, &cfg, authHandler, fieldHandler, bookingHandler)

	// Start Server
	log.Printf("Starting server on port :%s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}