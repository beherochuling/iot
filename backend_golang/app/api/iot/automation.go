package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	iotService "beesoft.ink/application/charge/app/service/iot"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type AutomationAPI struct {
	*BaseAPI
	automationService *iotService.AutomationService
}

func NewAutomationAPI() *AutomationAPI {
	return &AutomationAPI{
		BaseAPI:           &BaseAPI{},
		automationService: iotService.NewAutomationService(),
	}
}

func (api *AutomationAPI) Create(c fiber.Ctx) error {
	var automation iot.Automation
	if err := c.Bind().Body(&automation); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	if err := api.automationService.Create(&automation); err != nil {
		return api.ErrorResponse(c, "Failed to create automation", 500)
	}

	return api.SuccessResponse(c, automation)
}

func (api *AutomationAPI) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid automation ID", 400)
	}

	automation, err := api.automationService.GetByID(uint(id))
	if err != nil {
		return api.ErrorResponse(c, "Automation not found", 404)
	}

	return api.SuccessResponse(c, automation)
}

func (api *AutomationAPI) Update(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid automation ID", 400)
	}

	var automation iot.Automation
	if err := c.Bind().Body(&automation); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	automation.ID = uint(id)
	if err := api.automationService.Update(&automation); err != nil {
		return api.ErrorResponse(c, "Failed to update automation", 500)
	}

	return api.SuccessResponse(c, automation)
}

func (api *AutomationAPI) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid automation ID", 400)
	}

	if err := api.automationService.Delete(uint(id)); err != nil {
		return api.ErrorResponse(c, "Failed to delete automation", 500)
	}

	return api.SuccessResponse(c, fiber.Map{"message": "Automation deleted successfully"})
}

func (api *AutomationAPI) List(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	automations, err := api.automationService.List(offset, limit)
	if err != nil {
		return api.ErrorResponse(c, "Failed to get automations", 500)
	}

	return api.SuccessResponse(c, automations)
}

func (api *AutomationAPI) GetByHomeID(c fiber.Ctx) error {
	homeIDStr := c.Params("homeId")
	homeID, err := strconv.ParseUint(homeIDStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid home ID", 400)
	}

	automations, err := api.automationService.GetByHomeID(uint(homeID))
	if err != nil {
		return api.ErrorResponse(c, "Failed to get automations", 500)
	}

	return api.SuccessResponse(c, automations)
}

func (api *AutomationAPI) GetEnabled(c fiber.Ctx) error {
	automations, err := api.automationService.GetEnabled()
	if err != nil {
		return api.ErrorResponse(c, "Failed to get enabled automations", 500)
	}

	return api.SuccessResponse(c, automations)
}

func (api *AutomationAPI) ToggleEnabled(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid automation ID", 400)
	}

	if err := api.automationService.ToggleEnabled(uint(id)); err != nil {
		return api.ErrorResponse(c, "Failed to toggle automation", 500)
	}

	return api.SuccessResponse(c, fiber.Map{"message": "Automation status toggled successfully"})
}
