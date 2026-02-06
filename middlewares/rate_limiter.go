package middlewares

import (
    "time"
    
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/limiter"
)

func RateLimiter() fiber.Handler {
    return limiter.New(limiter.Config{
        Max:        100,
        Expiration: 1 * time.Minute,
        
        KeyGenerator: func(c *fiber.Ctx) string {
            return c.IP()
        },
        
        LimitReached: func(c *fiber.Ctx) error {
            return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
                "success": false,
                "message": "Rate limit exceeded",
                "error": fiber.Map{
                    "limit":       100,
                    "window":      "1 minute",
                    "retry_after": "60 seconds",
                },
            })
        },
        
        Storage: nil,
    })
}