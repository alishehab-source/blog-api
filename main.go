package main

import (
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    "blog-api/config"
    "blog-api/middlewares"
    "blog-api/routes"
    
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
    "github.com/joho/godotenv"
)

func main() {
    defer func() {
        if r := recover(); r != nil {
            log.Printf(" Application crashed: %v", r)
        }
    }()
    
    if err := godotenv.Load(); err != nil {
        log.Println("  Warning: .env file not found")
    }
    
    config.ConnectDatabase()
    defer config.CloseDatabase()
    
    app := fiber.New(fiber.Config{
        AppName:      "Blog API v1.0.0",
        ServerHeader: "Fiber",
        
        ErrorHandler: func(c *fiber.Ctx, err error) error {
            code := fiber.StatusInternalServerError
            if e, ok := err.(*fiber.Error); ok {
                code = e.Code
            }
            
            return c.Status(code).JSON(fiber.Map{
                "success": false,
                "message": "An error occurred",
                "error":   err.Error(),
            })
        },
    })
    
    app.Use(middlewares.Recovery())
    app.Use(middlewares.Logger())
    
    app.Use(cors.New(cors.Config{
        AllowOrigins:     "http://localhost:3000, http://localhost:5173, http://localhost:8080",
        AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
        AllowHeaders:     "Origin,Content-Type,Authorization,Accept",
        AllowCredentials: true,
        MaxAge:           int(12 * time.Hour / time.Second),
    }))
    
    app.Use(middlewares.RateLimiter())
    
    app.Use(func(c *fiber.Ctx) error {
        if c.Request().Header.ContentLength() > 10*1024*1024 {
            return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
                "success": false,
                "message": "Request body too large",
                "error":   "Maximum size allowed: 10MB",
            })
        }
        return c.Next()
    })
    
    routes.SetupRoutes(app)
    
    port := os.Getenv("SERVER_PORT")
    if port == "" {
        port = "8080"
    }
    
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    
    go func() {
        <-c
        log.Println(" Gracefully shutting down...")
        _ = app.Shutdown()
    }()

    log.Printf(" Server running on http://localhost:%s", port)
  
    if err := app.Listen(":" + port); err != nil {
        log.Fatalf(" Failed to start server: %v", err)
    }
    
    log.Println(" Server stopped gracefully")
}