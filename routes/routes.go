package routes

import (
    "blog-api/controllers"
    "blog-api/middlewares"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    app.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{
            "status":  "OK",
            "message": "Blog API is running",
            "version": "1.0.0",
        })
    })
    
    api := app.Group("/api/v1")
    
    posts := api.Group("/posts")
    
    posts.Get("/", controllers.GetAllPosts)
    posts.Get("/:id", controllers.GetPostByID)
    
    posts.Post("/", middlewares.AuthRequired(), controllers.CreatePost)
    posts.Put("/:id", middlewares.AuthRequired(), controllers.UpdatePost)
    posts.Delete("/:id", middlewares.AuthRequired(), controllers.DeletePost)
}