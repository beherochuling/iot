package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	iotService "beesoft.ink/application/charge/app/service/iot"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v3"
)

type UserAPI struct {
	*BaseAPI
	userService *iotService.UserService
}

func NewUserAPI() *UserAPI {
	return &UserAPI{
		BaseAPI:     &BaseAPI{},
		userService: iotService.NewUserService(),
	}
}

func (api *UserAPI) Create(c fiber.Ctx) error {
	var user iot.User
	if err := c.Bind().Body(&user); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	if err := api.userService.Create(&user); err != nil {
		return api.ErrorResponse(c, "Failed to create user", 500)
	}

	return api.SuccessResponse(c, user)
}

func (api *UserAPI) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid user ID", 400)
	}

	user, err := api.userService.GetByID(uint(id))
	if err != nil {
		return api.ErrorResponse(c, "User not found", 404)
	}

	return api.SuccessResponse(c, user)
}

func (api *UserAPI) GetByEmail(c fiber.Ctx) error {
	email := c.Query("email")
	if email == "" {
		return api.ErrorResponse(c, "Email parameter is required", 400)
	}

	user, err := api.userService.GetByEmail(email)
	if err != nil {
		return api.ErrorResponse(c, "User not found", 404)
	}

	return api.SuccessResponse(c, user)
}

func (api *UserAPI) Update(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid user ID", 400)
	}

	var user iot.User
	if err := c.Bind().Body(&user); err != nil {
		return api.ErrorResponse(c, "Invalid request body", 400)
	}

	user.ID = uint(id)
	if err := api.userService.Update(&user); err != nil {
		return api.ErrorResponse(c, "Failed to update user", 500)
	}

	return api.SuccessResponse(c, user)
}

func (api *UserAPI) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return api.ErrorResponse(c, "Invalid user ID", 400)
	}

	if err := api.userService.Delete(uint(id)); err != nil {
		return api.ErrorResponse(c, "Failed to delete user", 500)
	}

	return api.SuccessResponse(c, fiber.Map{"message": "User deleted successfully"})
}

func (api *UserAPI) List(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	offset := (page - 1) * limit

	users, err := api.userService.List(offset, limit)
	if err != nil {
		fmt.Print(err)
		return api.ErrorResponse(c, "Failed to get users", 500)
	}

	return api.SuccessResponse(c, users)
}
