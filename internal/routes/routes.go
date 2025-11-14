package routes

import (
	"sagara-booking-api/internal/handler"
	"sagara-booking-api/internal/middleware"
	"sagara-booking-api/pkg/config"
	"time"

	swagger "github.com/swaggo/fiber-swagger"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// SetupRoutes menerima semua dependensi
func SetupRoutes(
	app *fiber.App,
	cfg *config.Config,
	authHandler *handler.AuthHandler,
	fieldHandler *handler.FieldHandler,
	bookingHandler *handler.BookingHandler,
) { 

	// --- Swagger Documentation ---
	app.Get("/swagger/*", swagger.WrapHandler)
	
	// --- Middleware Global: Rate Limiter ---
	app.Use(limiter.New(limiter.Config{
		Max:        10, // 10 request
		Expiration: 10 * time.Second, // per 10 detik
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // Limit berdasarkan IP
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests",
			})
		},
	}))

	api := app.Group("/api/v1")

	// --- Rute Autentikasi ---
	api.Post("/register", authHandler.Register)
	api.Post("/login", authHandler.Login)

	// Instance Middleware Auth
	jwt := middleware.JwtMiddleware(*cfg)
	adminOnly := middleware.AdminMiddleware()

	// --- Rute Lapangan (Fields) ---
	// Endpoint 'admin only' (POST, PUT, DELETE)
	api.Post("/fields", jwt, adminOnly, fieldHandler.CreateField)
	api.Put("/fields/:id", jwt, adminOnly, fieldHandler.UpdateField)
	api.Delete("/fields/:id", jwt, adminOnly, fieldHandler.DeleteField)
	
	// Endpoint publik (GET)
	api.Get("/fields", fieldHandler.GetAllFields)
	api.Get("/fields/:id", fieldHandler.GetFieldByID)
	
	// --- Rute Booking ---
	// Endpoint booking memerlukan login, tapi tidak perlu admin
	api.Post("/bookings", jwt, bookingHandler.CreateBooking)
	
	// --- Rute Payment (Bonus) ---
	api.Post("/bookings/:id/pay", jwt, bookingHandler.ProcessPayment)
}