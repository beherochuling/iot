package aliyun

import (
	"fmt"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/tea"
)

type Config struct {
	AccessKey    string
	AccessSecret string
	Region       string
}

func NewAliyun(cfg *Config) *openapi.Client {
	client, err := openapi.NewClient(&openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKey),
		AccessKeySecret: tea.String(cfg.AccessSecret),
		Endpoint:        tea.String(fmt.Sprintf("iot.%s.aliyuncs.com", cfg.Region)),
	})
	if err != nil {
		return nil
	}

	return client
}
