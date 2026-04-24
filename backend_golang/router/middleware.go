package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

func Middleware(app *fiber.App) {
	app.Use(logger.New())
	app.Use(cors.New())
	app.Use(recover.New())

	// ctx := context.Background()

	// app.Use(middleware.NewStatInfluxDB(ctx, "backend"))
}
