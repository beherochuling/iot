package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	iotService "beesoft.ink/application/charge/app/service/iot"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

type DeviceLogAPI struct {
	*BaseAPI
	deviceLogService *iotService.DeviceLogService
}

func NewDeviceLogAPI() *DeviceLogAPI {
	return &DeviceLogAPI{
		BaseAPI:          &BaseAPI{},
		deviceLogService: iotService.NewDeviceLogService(),
	}
}

func (api *DeviceLogAPI) Create(c fiber.Ctx) error {
	var log iot.DeviceLog
	if err := c.Bind().Body(&log); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	if err := api.deviceLogService.Create(&log); err != nil {
		return api.ErrorResponse(c, "Failed to create device log", 500)
	}

	return api.SuccessResponse(c, log)
}

func (api *DeviceLogAPI) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return api.ErrorResponse(c, "Invalid log ID", 400)
	}

	log, err := api.deviceLogService.GetByID(id)
	if err != nil {
		return api.ErrorResponse(c, "Device log not found", 404)
	}

	return api.SuccessResponse(c, log)
}

func (api *DeviceLogAPI) GetByDeviceID(c fiber.Ctx) error {
	deviceIDStr := c.Params("deviceId")
	deviceID, err := strconv.ParseUint(deviceIDStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid device ID", 400)
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	logs, err := api.deviceLogService.GetByDeviceID(uint(deviceID), offset, limit)
	if err != nil {
		return api.ErrorResponse(c, "Failed to get device logs", 500)
	}

	return api.SuccessResponse(c, logs)
}

func (api *DeviceLogAPI) GetByEventType(c fiber.Ctx) error {
	eventType := iot.EventType(c.Query("event_type"))
	if eventType == "" {
		return api.ErrorResponse(c, "Event type parameter is required", 400)
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	logs, err := api.deviceLogService.GetByEventType(eventType, offset, limit)
	if err != nil {
		return api.ErrorResponse(c, "Failed to get device logs", 500)
	}

	return api.SuccessResponse(c, logs)
}

func (api *DeviceLogAPI) GetByTimeRange(c fiber.Ctx) error {
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")

	if startTimeStr == "" || endTimeStr == "" {
		return api.ErrorResponse(c, "Start time and end time parameters are required", 400)
	}

	startTime, err := time.Parse(time.RFC3339, startTimeStr)
	if err != nil {
		return api.ErrorResponse(c, "Invalid start time format", 400)
	}

	endTime, err := time.Parse(time.RFC3339, endTimeStr)
	if err != nil {
		return api.ErrorResponse(c, "Invalid end time format", 400)
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	logs, err := api.deviceLogService.GetByTimeRange(startTime, endTime, offset, limit)
	if err != nil {
		return api.ErrorResponse(c, "Failed to get device logs", 500)
	}

	return api.SuccessResponse(c, logs)
}

func (api *DeviceLogAPI) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return api.ErrorResponse(c, "Invalid log ID", 400)
	}

	if err := api.deviceLogService.Delete(id); err != nil {
		return api.ErrorResponse(c, "Failed to delete device log", 500)
	}

	return api.SuccessResponse(c, fiber.Map{"message": "Device log deleted successfully"})
}
