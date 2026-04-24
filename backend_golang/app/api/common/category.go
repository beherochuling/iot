package common

import (
	"beesoft.ink/application/charge/app/service/common"
	"github.com/gofiber/fiber/v3"
)

var Category category

type category struct{}

func (r *category) List(ctx fiber.Ctx) error {
	return common.Category.List(ctx)
}
func (r *category) Show(ctx fiber.Ctx) error {
	return ctx.JSON(fiber.Map{
		"message": "Hello, World1!",
	})
}
func (r *category) Store(ctx fiber.Ctx) error {
	err := common.Category.Store(ctx)
	if err != nil {
		return err
	}

	return ctx.Send(nil)
}
func (r *category) Update(c fiber.Ctx) error {
	return c.Render("home", fiber.Map{
		"title": "Homepage",
		"year":  1999,
	})
}
func (r *category) Destroy(c fiber.Ctx) error {
	return c.Render("home", fiber.Map{
		"title": "Homepage",
		"year":  1999,
	})
}
