package middleware

import (
	"sagara-booking-api/pkg/config"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// Constructor untuk middleware JWT
func JwtMiddleware(cfg config.Config) fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{
			Key:    []byte(cfg.JWTSecret),
			JWTAlg: jwtware.HS256,
		},
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: Invalid or expired token",
			})
		},
		ContextKey: "user", 
	})
}

// Middleware untuk mengecek role admin
func AdminMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Ambil data 'user' yang disimpan oleh JwtMiddleware
		claims := c.Locals("user")
		
		// Jika tidak ada (JwtMiddleware gagal atau tidak dipakai), tolak
		if claims == nil {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Forbidden: Admin access required",
			})
		}
		
		// Konversi (cast) claims ke tipe data token
		tokenData := claims.(*jwt.Token)
		mapClaims := tokenData.Claims.(jwt.MapClaims)

		// Cek 'role'
		role, ok := mapClaims["role"].(string)
		if !ok || role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Forbidden: Admin access required",
			})
		}
		
		// Jika lolos, lanjut ke handler berikutnya
		return c.Next()
	}
}