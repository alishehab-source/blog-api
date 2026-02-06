package controllers

import (
    "errors"
    
    "blog-api/config"
    "blog-api/models"
    "blog-api/utils"
    
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
)

func CreatePost(c *fiber.Ctx) error {
    var post models.Post
    
    if err := c.BodyParser(&post); err != nil {
        return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body", err.Error())
    }
    
    if err := utils.ValidateStruct(post); err != nil {
        return utils.ValidationErrorResponse(c, err)
    }
    
    if err := config.DB.Create(&post).Error; err != nil {
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to create post", err.Error())
    }
    
    return utils.SuccessResponse(c, fiber.StatusCreated, "Post created successfully", post)
}

func GetAllPosts(c *fiber.Ctx) error {
    var posts []models.Post
    
    result := config.DB.Order("created_at DESC").Find(&posts)
    
    if result.Error != nil {
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to fetch posts", result.Error.Error())
    }
    
    if len(posts) == 0 {
        return utils.SuccessResponse(c, fiber.StatusOK, "No posts found", []models.Post{})
    }
    
    return utils.SuccessResponse(c, fiber.StatusOK, "Posts retrieved successfully", posts)
}

func GetPostByID(c *fiber.Ctx) error {
    var post models.Post
    id := c.Params("id")
    
    if id == "" {
        return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid post ID", nil)
    }
    
    result := config.DB.First(&post, id)
    
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return utils.ErrorResponse(c, fiber.StatusNotFound, "Post not found", nil)
        }
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Database error", result.Error.Error())
    }
    
    return utils.SuccessResponse(c, fiber.StatusOK, "Post retrieved successfully", post)
}

func UpdatePost(c *fiber.Ctx) error {
    var post models.Post
    id := c.Params("id")
    
    if id == "" {
        return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid post ID", nil)
    }
    
    if err := config.DB.First(&post, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return utils.ErrorResponse(c, fiber.StatusNotFound, "Post not found", nil)
        }
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Database error", err.Error())
    }
    
    var updateData models.Post
    if err := c.BodyParser(&updateData); err != nil {
        return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid request body", err.Error())
    }
    
    if err := utils.ValidateStruct(updateData); err != nil {
        return utils.ValidationErrorResponse(c, err)
    }
    
    updates := map[string]interface{}{
        "title":    updateData.Title,
        "content":  updateData.Content,
        "category": updateData.Category,
    }
    
    if err := config.DB.Model(&post).Updates(updates).Error; err != nil {
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to update post", err.Error())
    }
    
    config.DB.First(&post, id)
    
    return utils.SuccessResponse(c, fiber.StatusOK, "Post updated successfully", post)
}

func DeletePost(c *fiber.Ctx) error {
    var post models.Post
    id := c.Params("id")
    
    if id == "" {
        return utils.ErrorResponse(c, fiber.StatusBadRequest, "Invalid post ID", nil)
    }
    
    if err := config.DB.First(&post, id).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return utils.ErrorResponse(c, fiber.StatusNotFound, "Post not found", nil)
        }
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Database error", err.Error())
    }
    
    if err := config.DB.Delete(&post).Error; err != nil {
        return utils.ErrorResponse(c, fiber.StatusInternalServerError, "Failed to delete post", err.Error())
    }
    
    return utils.SuccessResponse(c, fiber.StatusOK, "Post deleted successfully", fiber.Map{
        "deleted_id": post.ID,
    })
}