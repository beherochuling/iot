package influxdb

func NewInfluxDbOption() *InfluxDbOption {
	return &InfluxDbOption{
		endpoint: "http://localhost:8086",
		token:    "",
		org:      "beesoft",
		bucket:   "beesoft",
	}
}

type InfluxDbOption struct {
	endpoint string
	token    string
	org      string
	bucket   string
}

// 参数设置

func (r *InfluxDbOption) Endpoint(val string) *InfluxDbOption {
	r.endpoint = val

	return r
}
func (r *InfluxDbOption) Token(val string) *InfluxDbOption {
	r.token = val

	return r
}
func (r *InfluxDbOption) Org(val string) *InfluxDbOption {
	r.org = val

	return r
}
func (r *InfluxDbOption) Bucket(val string) *InfluxDbOption {
	r.bucket = val

	return r
}
