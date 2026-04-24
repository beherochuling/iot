package router

import (
	"beesoft.ink/application/charge/app/api/iot"
	"github.com/gofiber/fiber/v3"
)

func Iot(app *fiber.App) {
	api := app.Group("/api/iot")

	userAPI := iot.NewUserAPI()
	deviceAPI := iot.NewDeviceAPI()
	deviceLogAPI := iot.NewDeviceLogAPI()
	automationAPI := iot.NewAutomationAPI()

	users := api.Group("/users")
	{
		users.Post("/", userAPI.Create)
		users.Get("/", userAPI.List)
		users.Get("/:id", userAPI.GetByID)
		users.Get("/email", userAPI.GetByEmail)
		users.Put("/:id", userAPI.Update)
		users.Delete("/:id", userAPI.Delete)
	}

	devices := api.Group("/devices")
	{
		devices.Post("/", deviceAPI.Create)
		devices.Get("/", deviceAPI.List)
		devices.Get("/:id", deviceAPI.GetByID)
		devices.Put("/:id", deviceAPI.Update)
		devices.Delete("/:id", deviceAPI.Delete)
		devices.Put("/:id/status", deviceAPI.UpdateStatus)
		devices.Get("/home/:homeId", deviceAPI.GetByHomeID)
		devices.Get("/room/:roomId", deviceAPI.GetByRoomID)
		devices.Get("/type", deviceAPI.GetByType)
	}

	deviceLogs := api.Group("/device-logs")
	{
		deviceLogs.Post("/", deviceLogAPI.Create)
		deviceLogs.Get("/:id", deviceLogAPI.GetByID)
		deviceLogs.Delete("/:id", deviceLogAPI.Delete)
		deviceLogs.Get("/device/:deviceId", deviceLogAPI.GetByDeviceID)
		deviceLogs.Get("/event-type", deviceLogAPI.GetByEventType)
		deviceLogs.Get("/time-range", deviceLogAPI.GetByTimeRange)
	}

	automations := api.Group("/automations")
	{
		automations.Post("/", automationAPI.Create)
		automations.Get("/", automationAPI.List)
		automations.Get("/:id", automationAPI.GetByID)
		automations.Put("/:id", automationAPI.Update)
		automations.Delete("/:id", automationAPI.Delete)
		automations.Get("/home/:homeId", automationAPI.GetByHomeID)
		automations.Get("/enabled", automationAPI.GetEnabled)
		automations.Put("/:id/toggle", automationAPI.ToggleEnabled)
	}
}
