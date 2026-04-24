package boot

import (
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/gofiber/template/pug/v2"
	"github.com/spf13/viper"

	"beesoft.ink/application/charge/router"

	_ "github.com/go-sql-driver/mysql"
)

func Init() {
	LoadConfig()

	app := fiber.New(fiber.Config{
		Views:                   pug.New("./views", ".pug"),
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"0.0.0.0", "1.1.1.1/30"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
	})

	router.Middleware(app)
	router.Init(app)
	app.Use(func(ctx fiber.Ctx) error {
		return ctx.SendStatus(404)
	})

	log.Fatal(app.Listen(viper.GetString("server.address")))
}
func LoadConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("config")

	if err := viper.ReadInConfig(); err != nil {
		panic(fmt.Errorf("fatal error config file: %w", err))
	}
}
