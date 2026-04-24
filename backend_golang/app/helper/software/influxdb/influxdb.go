package influxdb

import (
	"context"
	"time"

	"github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

func NewInfluxDb(ctx context.Context, option *InfluxDbOption) *InfluxDb {
	return &InfluxDb{
		option: option,
		ctx:    ctx,
		client: influxdb2.NewClient(option.endpoint, option.token),
	}
}

type InfluxDb struct {
	option *InfluxDbOption
	ctx    context.Context
	client influxdb2.Client
}

func (r *InfluxDb) Write(p *write.Point) error {
	return r.client.WriteAPIBlocking(r.option.org, r.option.bucket).
		WritePoint(r.ctx, p)
}

func (r *InfluxDb) Query(sql string) (*api.QueryTableResult, error) {
	return r.client.QueryAPI(r.option.org).
		Query(r.ctx, sql)
}
func (r *InfluxDb) QueryRaw(sql string) (string, error) {
	return r.client.QueryAPI(r.option.org).
		QueryRaw(r.ctx, sql, nil)
}
func (r *InfluxDb) QueryParams(sql string) (*api.QueryTableResult, error) {
	return r.client.QueryAPI(r.option.org).
		QueryWithParams(r.ctx, sql, &InfluxDbCondition{
			mustParseTime("2022-02-17T11:27:23+01:00"),
			"field",
			24.4,
		})
}
func (r *InfluxDb) QueryRawParams(sql string) (string, error) {
	return r.client.QueryAPI(r.option.org).
		QueryRawWithParams(r.ctx, sql, nil, &InfluxDbCondition{
			mustParseTime("2022-02-17T11:27:23+01:00"),
			"field",
			24.4,
		})
}

func mustParseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

type InfluxDbCondition struct {
	Start time.Time `json:"start"`
	Field string    `json:"field"`
	Value float64   `json:"value"`
}
