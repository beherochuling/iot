# 中国移动 IoT Pulsar SDK (Go)

这是中国移动 OneNET IoT 平台的 Pulsar 消息订阅 Go SDK，从 Java 版本迁移而来。

## 功能特性

- 支持 Pulsar SSL 连接
- 自定义 IoT 认证机制
- AES 加密消息解密
- 消息自动确认
- 优雅关闭支持

## 安装

```bash
go get github.com/apache/pulsar-client-go/pulsar
```

## 快速开始

### 基本使用

```go
package main

import (
    "log"
    "time"
    "beesoft.ink/application/charge/app/helper/org/chinamobile"
)

func main() {
    config := chinamobile.NewConfig(
        "your-access-id",
        "your-secret-key",
    )
    
    config.UseInternational()
    
    iot := chinamobile.NewChinaMobileIoT(config)
    
    handler := func(message *chinamobile.PulsarMessage) error {
        log.Printf("Received message:")
        log.Printf("  MessageID: %s", message.MessageID)
        log.Printf("  PublishTime: %d", message.PublishTime)
        log.Printf("  DecryptedData: %s", message.DecryptedData)
        return nil
    }
    
    err := iot.StartConsumer(handler)
    if err != nil {
        log.Fatal(err)
    }
    
    time.Sleep(60 * time.Second)
    
    iot.StopConsumer()
}
```

### 配置选项

```go
config := chinamobile.NewConfig("access-id", "secret-key")

config.UseDomestic()

config.UseInternational()

config.WithSubscriptionName("custom-subscription-name")

config.WithBrokerUrl("pulsar+ssl://custom-url:6651/")
```

## API 文档

### 配置 (Config)

- `NewConfig(iotAccessId, iotSecretKey string) *Config` - 创建新配置
- `UseDomestic() *Config` - 使用国内服务器
- `UseInternational() *Config` - 使用国际服务器
- `WithSubscriptionName(name string) *Config` - 设置订阅名称
- `WithBrokerUrl(url string) *Config` - 设置自定义 Broker URL

### 客户端 (ChinaMobileIoT)

- `NewChinaMobileIoT(config *Config) *ChinaMobileIoT` - 创建客户端实例
- `StartConsumer(handler MessageHandler) error` - 启动消费者
- `StopConsumer() error` - 停止消费者
- `IsConsumerRunning() bool` - 检查消费者运行状态

### 消息处理器 (MessageHandler)

```go
type MessageHandler func(message *PulsarMessage) error

type PulsarMessage struct {
    MessageID     string
    PublishTime   int64
    Payload       string
    RawData       []byte
    DecryptedData string
}
```

### 认证 (IoTAuthentication)

- `NewIoTAuthentication(iotAccessId, iotSecretKey string) *IoTAuthentication` - 创建认证实例
- `GetToken() string` - 获取认证 Token
- `GetMethodName() string` - 获取认证方法名

### 加密工具 (AESBase64Utils)

- `DecryptAES(encryptedData, secretKey string) (string, error)` - AES 解密

## 服务器地址

- 国内：`pulsar+ssl://iot-north-mq.heclouds.com:6651/`
- 国际：`pulsar+ssl://203.142.111.134:11006/`

## 测试

```bash
go test -v ./app/helper/org/chinamobile/...
```

## 注意事项

1. 消息使用 AES 加密，解密密钥为 `iotSecretKey[8:24]`
2. Token 生成使用 SHA256 双重哈希
3. 订阅模式为 Failover
4. 默认允许不安全的 TLS 连接

## 参考

本 SDK 参考中国移动 OneNET IoT 平台 Java SDK 实现。


