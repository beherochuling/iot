package test

import "github.com/gofiber/fiber/v3"

var Test test

type test struct{}

func (r *test) Get(ctx fiber.Ctx) error {
	return ctx.JSON(fiber.Map{
		"message": "Hello, World1!",
	})
}
func (r *test) Post(ctx fiber.Ctx) error {
	data := ctx.Body()
	return ctx.Send(data)
}
func (r *test) Template(c fiber.Ctx) error {
	return c.Render("home", fiber.Map{
		"title": "Homepage",
		"year":  1999,
	})
}
