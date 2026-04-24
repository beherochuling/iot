package iot

import (
	"github.com/gofiber/fiber/v3"
)

type BaseAPI struct{}

func (api *BaseAPI) SuccessResponse(c fiber.Ctx, data interface{}) error {
	return c.JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

func (api *BaseAPI) ErrorResponse(c fiber.Ctx, message string, code int) error {
	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error":   message,
	})
}

func (api *BaseAPI) PaginationResponse(c fiber.Ctx, data interface{}, total int64, page, limit int) error {
	return c.JSON(fiber.Map{
		"success": true,
		"data":    data,
		"pagination": fiber.Map{
			"total":  total,
			"page":   page,
			"limit":  limit,
			"pages":  (total + int64(limit) - 1) / int64(limit),
		},
	})
}
