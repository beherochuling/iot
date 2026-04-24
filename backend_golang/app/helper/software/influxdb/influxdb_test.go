package influxdb

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/influxdata/influxdb-client-go/v2"
)

func TestInfluxdbWrite(t *testing.T) {
	ctx := context.Background()

	token := "XecTzTOqa-LLg5XrMfJgEIzudCwItrplpDQFjg_dOlF6zkTwYcLV32JExkw77bREHTugQvFdLf7ne6LrWiwQpg=="

	p := influxdb2.NewPointWithMeasurement("temperature").
		AddTag("location", "office").
		AddField("value", 23.5).
		SetTime(time.Now())

	err := NewInfluxDb(ctx, NewInfluxDbOption().Token(token)).
		Write(p)
	if err != nil {
		panic(err)
	}
}
func TestInfluxdbQuery(t *testing.T) {
	ctx := context.Background()

	token := "XecTzTOqa-LLg5XrMfJgEIzudCwItrplpDQFjg_dOlF6zkTwYcLV32JExkw77bREHTugQvFdLf7ne6LrWiwQpg=="
	bucket := "beesoft"

	sql := fmt.Sprintf(`from(bucket:"%s")|> range(start: -12h)|> filter(fn: (r) => r._measurement == "temperature")`, bucket)

	result, err := NewInfluxDb(ctx, NewInfluxDbOption().Token(token)).
		Query(sql)
	if err != nil {
		panic(err)
	}

	for result.Next() {
		fmt.Printf("Value: %v\n", result.Record().Value())
	}
	if result.Err() != nil {
		panic(err)
	}
}
func TestInfluxdbQueryParams(t *testing.T) {
	ctx := context.Background()

	token := "XecTzTOqa-LLg5XrMfJgEIzudCwItrplpDQFjg_dOlF6zkTwYcLV32JExkw77bREHTugQvFdLf7ne6LrWiwQpg=="
	bucket := "beesoft"

	sql := fmt.Sprintf(`from(bucket:"%s")|> range(start: -12h)|> filter(fn: (r) => r._measurement == "temperature")`, bucket)

	result, err := NewInfluxDb(ctx, NewInfluxDbOption().Token(token)).
		QueryParams(sql)
	if err != nil {
		panic(err)
	}

	for result.Next() {
		fmt.Printf("Value: %v\n", result.Record().Value())
	}
	if result.Err() != nil {
		panic(err)
	}
}
func TestInfluxdbQueryRaw(t *testing.T) {
	ctx := context.Background()

	token := "XecTzTOqa-LLg5XrMfJgEIzudCwItrplpDQFjg_dOlF6zkTwYcLV32JExkw77bREHTugQvFdLf7ne6LrWiwQpg=="
	bucket := "beesoft"

	sql := fmt.Sprintf(`from(bucket:"%s")|> range(start: -12h)|> filter(fn: (r) => r._measurement == "temperature")`, bucket)

	result, err := NewInfluxDb(ctx, NewInfluxDbOption().Token(token)).
		QueryRaw(sql)
	if err != nil {
		panic(err)
	}

	fmt.Printf(result)
}
func TestInfluxdbQueryRawParams(t *testing.T) {
	ctx := context.Background()

	token := "XecTzTOqa-LLg5XrMfJgEIzudCwItrplpDQFjg_dOlF6zkTwYcLV32JExkw77bREHTugQvFdLf7ne6LrWiwQpg=="
	bucket := "beesoft"
	timeRange := "-12h"

	sql := fmt.Sprintf(`from(bucket:"%s")|> range(start: %s)|> filter(fn: (r) => r._measurement == "temperature")`, bucket, timeRange)

	result, err := NewInfluxDb(ctx, NewInfluxDbOption().Token(token)).
		QueryRawParams(sql)
	if err != nil {
		panic(err)
	}

	fmt.Printf(result)
}
