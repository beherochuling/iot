package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	iotService "beesoft.ink/application/charge/app/service/iot"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type DeviceAPI struct {
	*BaseAPI
	deviceService *iotService.DeviceService
}

func NewDeviceAPI() *DeviceAPI {
	return &DeviceAPI{
		BaseAPI:       &BaseAPI{},
		deviceService: iotService.NewDeviceService(),
	}
}

func (api *DeviceAPI) Create(c fiber.Ctx) error {
	var device iot.Device
	if err := c.Bind().Body(&device); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	if err := api.deviceService.Create(&device); err != nil {
		return api.ErrorResponse(c, "Failed to create device", 500)
	}

	return api.SuccessResponse(c, device)
}

func (api *DeviceAPI) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid device ID", 400)
	}

	device, err := api.deviceService.GetByID(uint(id))
	if err != nil {
		return api.ErrorResponse(c, "Device not found", 404)
	}

	return api.SuccessResponse(c, device)
}

func (api *DeviceAPI) Update(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid device ID", 400)
	}

	var device iot.Device
	if err := c.Bind().Body(&device); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	device.ID = uint(id)
	if err := api.deviceService.Update(&device); err != nil {
		return api.ErrorResponse(c, "Failed to update device", 500)
	}

	return api.SuccessResponse(c, device)
}

func (api *DeviceAPI) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid device ID", 400)
	}

	if err := api.deviceService.Delete(uint(id)); err != nil {
		return api.ErrorResponse(c, "Failed to delete device", 500)
	}

	return api.SuccessResponse(c, fiber.Map{"message": "Device deleted successfully"})
}

func (api *DeviceAPI) List(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	devices, err := api.deviceService.List(offset, limit)
	if err != nil {
		return api.ErrorResponse(c, "Failed to get devices", 500)
	}

	return api.SuccessResponse(c, devices)
}

func (api *DeviceAPI) GetByHomeID(c fiber.Ctx) error {
	homeIDStr := c.Params("homeId")
	homeID, err := strconv.ParseUint(homeIDStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid home ID", 400)
	}

	devices, err := api.deviceService.GetByHomeID(uint(homeID))
	if err != nil {
		return api.ErrorResponse(c, "Failed to get devices", 500)
	}

	return api.SuccessResponse(c, devices)
}

func (api *DeviceAPI) GetByRoomID(c fiber.Ctx) error {
	roomIDStr := c.Params("roomId")
	roomID, err := strconv.ParseUint(roomIDStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid room ID", 400)
	}

	devices, err := api.deviceService.GetByRoomID(uint(roomID))
	if err != nil {
		return api.ErrorResponse(c, "Failed to get devices", 500)
	}

	return api.SuccessResponse(c, devices)
}

func (api *DeviceAPI) UpdateStatus(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid device ID", 400)
	}

	var req struct {
		Status iot.DeviceStatus `json:"status"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	if err := api.deviceService.UpdateStatus(uint(id), req.Status); err != nil {
		return api.ErrorResponse(c, "Failed to update device status", 500)
	}

	return api.SuccessResponse(c, fiber.Map{"message": "Device status updated successfully"})
}

func (api *DeviceAPI) GetByType(c fiber.Ctx) error {
	deviceType := iot.DeviceType(c.Query("type"))
	if deviceType == "" {
		return api.ErrorResponse(c, "Device type parameter is required", 400)
	}

	devices, err := api.deviceService.GetByType(deviceType)
	if err != nil {
		return api.ErrorResponse(c, "Failed to get devices", 500)
	}

	return api.SuccessResponse(c, devices)
}
