package common

import (
	"beesoft.ink/application/charge/app/g"
	model "beesoft.ink/application/charge/app/model/common"
	"github.com/gofiber/fiber/v3"
	"log"
)

var Category category

type category struct{}

func (r *category) List(ctx fiber.Ctx) error {
	var items []model.Category
	err := g.DB().Find(&items)
	if err != nil {
		panic(err)
	}

	for _, item := range items {
		log.Printf("User: %v", item)
	}

	return ctx.JSON(items)
}
func (r *category) Show(ctx fiber.Ctx) error {
	return ctx.JSON(fiber.Map{
		"message": "Hello, World1!",
	})
}
func (r *category) Store(ctx fiber.Ctx) error {
	newUser := model.Category{
		Title: "Alice",
	}
	_, err := g.DB().Insert(&newUser)
	if err != nil {
		panic(err)
	}

	return nil
}
func (r *category) Update(ctx fiber.Ctx) error {
	category := model.Category{Title: "Alice"}
	_, err := g.DB().ID(1).Update(&category)
	if err != nil {
		panic(err)
	}

	return nil
}
func (r *category) Destroy(ctx fiber.Ctx) error {
	_, err := g.DB().ID(1).Delete(&model.Category{})
	if err != nil {
		log.Fatal("Delete failed:", err)
	}

	return nil
}

// func listCategories(ctx *fiber.Ctx) error {
// 	var categories []model.Category
// 	err := g.DB().Find(&categories)
// 	if err != nil {
// 		return ctx.JSON(fiber.Map{
// 			"error": "Could not list categories",
// 		})
// 	}
// 	return ctx.JSON(categories)
// }

// func showCategory(ctx *fiber.Ctx) error {
// 	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
// 	if err != nil {
// 		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid category ID",
// 		})
// 	}
// 	var category model.Category
// 	has, err := g.DB().ID(id).Get(&category)
// 	if err != nil {
// 		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Could not retrieve category",
// 		})
// 	}
// 	if !has {
// 		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
// 			"error": "Category not found",
// 		})
// 	}
// 	return ctx.JSON(category)
// }
// func storeCategory(ctx *fiber.Ctx) error {
// 	category := new(model.Category)
// 	if err := ctx.Bind(category); err != nil {
// 		return ctx.SendStatus(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid input",
// 		})
// 	}
// 	_, err := g.DB().Insert(category)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Could not create category",
// 		})
// 	}
// 	return c.Status(fiber.StatusCreated).JSON(category)
// }
// func updateCategory(ctx *fiber.Ctx) error {
// 	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
// 	if err != nil {
// 		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid category ID",
// 		})
// 	}
//
// 	category := new(model.Category)
// 	if err := c.BodyParser(category); err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid input",
// 		})
// 	}
//
// 	category.Id = id
// 	_, err = engine.ID(id).Update(category)
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Could not update category",
// 		})
// 	}
// 	return c.JSON(category)
// }
// func destroyCategory(c *fiber.Ctx) error {
// 	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
// 	if err != nil {
// 		return c.(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid category ID",
// 		})
// 	}
// 	_, err = g.DB().ID(id).Delete(&model.Category{})
// 	if err != nil {
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Could not delete category",
// 		})
// 	}
// 	return c.SendStatus(fiber.StatusNoContent)
// }
