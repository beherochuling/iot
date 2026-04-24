package amqp

import (
	"context"
	"testing"
)

func TestAmqp(t *testing.T) {
	ctx := context.Background()

	NewManager(&AmqpConfig{
		Address:  "1031528158909895.iot-amqp.cn-shanghai.aliyuncs.com",
		Username: "LTAI5t8yZtzcymHhhkN5t6BM",
		Password: "WUybvKxZ9ulQADPtSlZNZlbgVlY5C0",
	}).startReceiveMessage(ctx)
}
func TestAmqpAliyun(t *testing.T) {
	ctx := context.Background()

	NewAliyunManager(&AliyunAmqpConfig{
		Region: "cn-shanghai",
		Port:   1883,
		// AccessKey:       "LTAI5t8yZtzcymHhhkN5t6BM",
		// AccessSecret:    "WUybvKxZ9ulQADPtSlZNZlbgVlY5C0",
		ProductKey:      "a1dBPIlQGSc",
		DeviceName:      "light11",
		Password:        "8d0752d363ab7e63823c84a983a3e8192d7eb5a429665dbd2c1e5d9b2e067180",
		IotInstanceId:   "${YourIotInstanceId}",
		ConsumerGroupId: "${YourConsumerGroupId}",
		ClientId:        "${YourClientId}",
	}).startReceiveMessage(ctx)
}
