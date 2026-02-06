package middlewares

import (
    "fmt"
    "time"
    
    "github.com/gofiber/fiber/v2"
)

func Logger() fiber.Handler {
    return func(c *fiber.Ctx) error {
        start := time.Now()
        
        err := c.Next()
        
        latency := time.Since(start)
        statusCode := c.Response().StatusCode()
        method := c.Method()
        path := c.Path()
        ip := c.IP()
        
        var statusColor string
        switch {
        case statusCode >= 200 && statusCode < 300:
            statusColor = "\033[32m"
        case statusCode >= 300 && statusCode < 400:
            statusColor = "\033[36m"
        case statusCode >= 400 && statusCode < 500:
            statusColor = "\033[33m"
        default:
            statusColor = "\033[31m"
        }
        resetColor := "\033[0m"
        
        fmt.Printf(
            "%s[%3d]%s | %13v | %15s | %-7s %s\n",
            statusColor,
            statusCode,
            resetColor,
            latency,
            ip,
            method,
            path,
        )
        
        return err
    }
}