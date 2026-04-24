package mqtt

import (
	"context"
	"testing"
)

func TestMqtt(t *testing.T) {
	ctx := context.Background()

	NewManager(ctx, &Config{
		Host:     "localhost",
		Port:     1883,
		Username: "",
		Password: "",
		ClientId: "beesoft",
	})
}
func TestMqttEmqx(t *testing.T) {
	ctx := context.Background()

	NewManager(ctx, &Config{
		Host:     "broker.emqx.io",
		Port:     1883,
		Username: "",
		Password: "",
		ClientId: "beesoft",
	})
}
func TestMqttAliyun(t *testing.T) {
	ctx := context.Background()

	NewManager(ctx, &Config{
		Host:     "a1dBPIlQGSc.iot-as-mqtt.cn-shanghai.aliyuncs.com",
		Port:     1883,
		Username: "light11&a1dBPIlQGSc",
		Password: "8d0752d363ab7e63823c84a983a3e8192d7eb5a429665dbd2c1e5d9b2e067180",
		ClientId: "a1dBPIlQGSc.light11|securemode=2,signmethod=hmacsha256,timestamp=1756776232516|",
	})
}

func TestAliyunMqtt(t *testing.T) {
	ctx := context.Background()

	NewAliyunManager(ctx, &AliyunConfig{
		Region:     "cn-shanghai",
		Port:       1883,
		ProductKey: "a1dBPIlQGSc",
		DeviceName: "light11",
		Password:   "8d0752d363ab7e63823c84a983a3e8192d7eb5a429665dbd2c1e5d9b2e067180",
	})
}
