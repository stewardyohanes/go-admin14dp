package response

import "github.com/gofiber/fiber/v2"

type Response struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func Success(c *fiber.Ctx, message string, data interface{}) error {
	return c.JSON(Response{
		Status:  true,
		Message: message,
		Data:    data,
	})
}

func Error(c *fiber.Ctx, message string, err error) error {
	return c.Status(500).JSON(Response{
		Status:  false,
		Message: message,
		Error:   err.Error(),
	})
}

func BadRequest(c *fiber.Ctx, message string, err error) error {
	return c.Status(400).JSON(Response{
		Status:  false,
		Message: message,
		Error:   err.Error(),
	})
}

func ValidationError(c *fiber.Ctx, err error) error {
	return c.Status(422).JSON(Response{
		Status:  false,
		Message: "Validation failed",
		Error:   err.Error(),
	})
}

func NotFound(c *fiber.Ctx, message string) error {
	return c.Status(404).JSON(Response{
		Status:  false,
		Message: message,
	})
}