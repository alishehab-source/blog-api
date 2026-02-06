package middlewares

import (
    "os"
    "strings"
    
    "blog-api/utils"
    "github.com/gofiber/fiber/v2"
)

func AuthRequired() fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get("Authorization")
        
        if authHeader == "" {
            return utils.ErrorResponse(
                c,
                fiber.StatusUnauthorized,
                "Authorization header is required",
                "Please provide Bearer token in Authorization header",
            )
        }
        
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            return utils.ErrorResponse(
                c,
                fiber.StatusUnauthorized,
                "Invalid authorization format",
                "Use format: Bearer <token>",
            )
        }
        
        token := parts[1]
        
        expectedToken := os.Getenv("API_SECRET_KEY")
        if token != expectedToken {
            return utils.ErrorResponse(
                c,
                fiber.StatusUnauthorized,
                "Invalid or expired token",
                nil,
            )
        }
        
        c.Locals("user_id", "123")
        c.Locals("user_role", "admin")
        
        return c.Next()
    }
}