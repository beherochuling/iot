package middleware

import (
	"beesoft.ink/application/charge/app/helper/software/influxdb"
	"context"
	"fmt"
	"github.com/gofiber/fiber/v3"
	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"time"
)

func NewStatInfluxDB(ctx context.Context, slug string) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := "AmAe-1TjTZM4hD09jW_jZlPPJYfK6xzl5cCHpKW0lFLnXMxUqrhO8ScB9zCS8nMTcQcXOVqFklt0y6rbJm8Xsg=="

		start := time.Now()
		mainError := c.Next()
		duration := time.Since(start)

		p := influxdb2.NewPointWithMeasurement("http_requests").
			AddTag("method", c.Method()).
			AddTag("path", c.Path()).
			AddField("status", c.Response().StatusCode()).
			AddField("duration_ms", duration.Milliseconds()).
			SetTime(time.Now())

		err := influxdb.NewInfluxDb(ctx, influxdb.NewInfluxDbOption().Token(token)).
			Write(p)
		if err != nil {
			fmt.Printf("influxdb write error: %v\n", err)
		}

		return mainError
	}
}
