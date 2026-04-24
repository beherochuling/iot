package amqp

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"time"
)

type AliyunConfig struct {
	Region          string // 区域
	Port            int    // 端口
	Password        string // 密码
	AccessKey       string // 账号
	AccessSecret    string // 密码
	ProductKey      string // 产品标识
	DeviceName      string // 设备标识
	IotInstanceId   string // 实例
	ConsumerGroupId string // 消费组
	ClientId        string // 客户端
}

func NewAliyunManager(cfg *AliyunConfig) *Manager {
	timestamp := time.Now().UnixNano() / 1000000

	address := fmt.Sprintf("%s.iot-as-mqtt.%s.aliyuncs.com:%d", cfg.ProductKey, cfg.Region, cfg.Port)
	username := fmt.Sprintf("%s|authMode=aksign,signMethod=Hmacsha1,consumerGroupId=%s,authId=%s,iotInstanceId=%s,timestamp=%d|",
		cfg.ClientId, cfg.ConsumerGroupId, cfg.AccessKey, cfg.IotInstanceId, timestamp)
	stringToSign := fmt.Sprintf("authId=%s&timestamp=%d", cfg.AccessKey, timestamp)
	sign := Sign([]byte(cfg.AccessSecret), []byte(stringToSign))
	password := base64.StdEncoding.EncodeToString(sign)

	return NewManager(&Config{
		Address:  address,
		Username: username,
		Password: password,
	})
}
func Sign(key, data []byte) []byte {
	crypt := hmac.New(sha1.New, key)
	crypt.Write(data)
	return crypt.Sum(nil)
}
