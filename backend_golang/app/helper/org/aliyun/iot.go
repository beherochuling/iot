package aliyun

import (
	"context"
	"fmt"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	iot20180120 "github.com/alibabacloud-go/iot-20180120/v6/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
)

const (
	AliyunTopicUserGet = "/%s/%s/user/get"
)

type IotConfig struct {
	InstanceId string
	ProductKey string
	DeviceName string
}

func NewIotManager(ctx context.Context, client openapi.Client, cfg *IotConfig) *IotManager {
	return &IotManager{
		cfg: cfg,
		ctx: ctx,
		client: &iot20180120.Client{
			Client: client,
		},
	}
}

type IotManager struct {
	cfg    *IotConfig
	ctx    context.Context
	client *iot20180120.Client
}

func (r IotManager) Publish(topic, message string) error {
	pubRequest := &iot20180120.PubRequest{
		IotInstanceId:  tea.String(r.cfg.InstanceId),
		ProductKey:     tea.String(r.cfg.ProductKey),
		DeviceName:     tea.String(r.cfg.DeviceName),
		TopicFullName:  tea.String(fmt.Sprintf(topic, r.cfg.ProductKey, r.cfg.DeviceName)),
		MessageContent: tea.String(message),
	}
	runtime := &util.RuntimeOptions{}
	_, err := r.client.PubWithOptions(pubRequest, runtime)
	return err
}
