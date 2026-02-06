package utils

import (
    "github.com/go-playground/validator/v10"
    "github.com/gofiber/fiber/v2"
)

type Response struct {
    Success bool        `json:"success"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
    Error   interface{} `json:"error,omitempty"`
}

var validate = validator.New()

func ValidateStruct(data interface{}) error {
    return validate.Struct(data)
}

func SuccessResponse(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
    return c.Status(statusCode).JSON(Response{
        Success: true,
        Message: message,
        Data:    data,
    })
}

func ErrorResponse(c *fiber.Ctx, statusCode int, message string, err interface{}) error {
    return c.Status(statusCode).JSON(Response{
        Success: false,
        Message: message,
        Error:   err,
    })
}

func ValidationErrorResponse(c *fiber.Ctx, err error) error {
    var errors []string
    
    if validationErrors, ok := err.(validator.ValidationErrors); ok {
        for _, fieldError := range validationErrors {
            errors = append(errors, getErrorMessage(fieldError))
        }
    } else {
        errors = append(errors, err.Error())
    }
    
    return ErrorResponse(c, fiber.StatusBadRequest, "Validation failed", errors)
}

func getErrorMessage(fe validator.FieldError) string {
    switch fe.Tag() {
    case "required":
        return fe.Field() + " is required"
    case "min":
        return fe.Field() + " must be at least " + fe.Param() + " characters"
    case "max":
        return fe.Field() + " must be at most " + fe.Param() + " characters"
    default:
        return fe.Field() + " is invalid"
    }
}