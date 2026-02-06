package middlewares

import (
    "fmt"
    "log"
    "runtime/debug"
    
    "blog-api/utils"
    "github.com/gofiber/fiber/v2"
)

func Recovery() fiber.Handler {
    return func(c *fiber.Ctx) error {
        defer func() {
            if r := recover(); r != nil {
                log.Printf("❌ PANIC RECOVERED: %v", r)
                log.Printf("Stack trace:\n%s", debug.Stack())
                
                utils.ErrorResponse(
                    c,
                    fiber.StatusInternalServerError,
                    "Internal server error occurred",
                    fmt.Sprintf("%v", r),
                )
            }
        }()
        
        return c.Next()
    }
}