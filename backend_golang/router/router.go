package router

import (
	"beesoft.ink/application/charge/app/api/common"
	"beesoft.ink/application/charge/app/api/test"
	"github.com/gofiber/fiber/v3"
)

func Init(app *fiber.App) {
	api := app.Group("/api")

	v1 := api.Group("/v1")
	v1.Post("/echo", test.Test.Post)

	// AuthBefore(router)
	// Common(router)
	// // test
	// Translation(router)

	// r := router.Group("")
	// r.Use(middleware.JWTWithConfig(middleware.JWTConfig{
	// 	SigningKey: []byte(viper.GetString("server.key")),
	// 	ContextKey: "token",
	// 	// Claims:     &jwt.MapClaims{},
	// }))

	// AuthAfter(v1)
	Category(v1)
	Iot(app)

	v2 := api.Group("/v2")
	v2.Post("/echo", test.Test.Post)
}

// func AuthBefore(router *echo.Group) {
// 	r := router.Group("/auth")

// 	r.Post("/send-verification-code", auth.Auth.SendVerificationCode) // 发送验证码
// 	r.Post("/login", auth.Auth.Login)                                 // 登录
// }
// func Common(router *echo.Group) {
// 	r := router.Group("/common")

// 	r.Get("/categories", common.Garage.Categories) // 分类
// }

// // test

// func Translation(router fiber.Router) {
// 	r := router.Group("/translation")
//
// 	r.Get("/ifly", test.Translation.Ifly)
// }

//	func AuthAfter(router fiber.Router) {
//		r := router.Group("/auth")
//
//		r.Post("/logout", auth.Auth.Logout)
//		r.Get("/profile", auth.Auth.Profile)
//	}
func Category(router fiber.Router) {
	r := router.Group("/categories")

	r.Get("", common.Category.List)
	r.Get("/:id", common.Category.Show)
	r.Post("", common.Category.Store)
	r.Put("/:id", common.Category.Update)
	r.Delete("/:id", common.Category.Destroy)
}
