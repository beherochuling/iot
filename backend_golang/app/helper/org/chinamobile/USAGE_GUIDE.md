# 中国移动 IoT SDK 使用指南

## 快速开始

### 1. 安装依赖

SDK 已经包含在项目中，确保 go.mod 中有以下依赖：

```bash
go get github.com/apache/pulsar-client-go/pulsar
```

### 2. 配置

在 `config/config.yaml` 中添加配置：

```yaml
org:
  chinamobile:
    iot:
      default:
        accessId: "your-access-id"
        secretKey: "your-secret-key"
        subscriptionName: "your-subscription-name"
        brokerUrl: "pulsar+ssl://203.142.111.134:11006/"
        region: "international"
```

### 3. 基本使用

```go
package main

import (
    "log"
    "time"
    "beesoft.ink/application/charge/app/helper/org/chinamobile"
)

func main() {
    // 创建配置
    config := chinamobile.NewConfig(
        "your-access-id",
        "your-secret-key",
    )
    
    // 使用国际服务器
    config.UseInternational()
    
    // 创建 IoT 客户端
    iot := chinamobile.NewChinaMobileIoT(config)
    
    // 定义消息处理器
    handler := func(message *chinamobile.PulsarMessage) error {
        log.Printf("收到消息:")
        log.Printf("  消息ID: %s", message.MessageID)
        log.Printf("  发布时间: %d", message.PublishTime)
        log.Printf("  原始负载: %s", message.Payload)
        log.Printf("  解密数据: %s", message.DecryptedData)
        return nil
    }
    
    // 启动消费者
    err := iot.StartConsumer(handler)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Println("消费者已启动，等待消息...")
    
    // 运行一段时间
    time.Sleep(60 * time.Second)
    
    // 停止消费者
    err = iot.StopConsumer()
    if err != nil {
        log.Fatal(err)
    }
    
    log.Println("消费者已停止")
}
```

## 高级用法

### 使用配置加载器

```go
package main

import (
    "log"
    "beesoft.ink/application/charge/app/helper/org/chinamobile"
    "github.com/spf13/viper"
)

func main() {
    // 加载配置文件
    v := viper.New()
    v.SetConfigFile("config/config.yaml")
    v.ReadInConfig()
    
    // 创建配置加载器
    loader := chinamobile.NewConfigLoader(v)
    
    // 从配置文件加载 IoT 配置
    iot, err := loader.CreateIoT("default")
    if err != nil {
        log.Fatal(err)
    }
    
    // 使用 IoT 客户端
    handler := func(message *chinamobile.PulsarMessage) error {
        log.Printf("收到: %s", message.DecryptedData)
        return nil
    }
    
    iot.StartConsumer(handler)
}
```

### 自定义配置

```go
config := chinamobile.NewConfig("access-id", "secret-key")

// 使用国内服务器
config.UseDomestic()

// 使用国际服务器
config.UseInternational()

// 自定义订阅名称
config.WithSubscriptionName("my-custom-subscription")

// 自定义 Broker URL
config.WithBrokerUrl("pulsar+ssl://custom-url:6651/")
```

### 错误处理

```go
handler := func(message *chinamobile.PulsarMessage) error {
    // 处理消息
    if err := processMessage(message); err != nil {
        // 记录错误但不影响确认
        log.Printf("处理消息失败: %v", err)
    }
    
    // 返回 nil 表示消息已处理（会被确认）
    // 返回错误会记录但消息仍然会被确认
    return nil
}
```

### 优雅关闭

```go
package main

import (
    "os"
    "os/signal"
    "syscall"
    "beesoft.ink/application/charge/app/helper/org/chinamobile"
)

func main() {
    config := chinamobile.NewConfig("access-id", "secret-key")
    iot := chinamobile.NewChinaMobileIoT(config)
    
    handler := func(message *chinamobile.PulsarMessage) error {
        // 处理消息
        return nil
    }
    
    iot.StartConsumer(handler)
    
    // 监听系统信号
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    
    // 等待信号
    <-sigChan
    
    // 优雅关闭
    iot.StopConsumer()
}
```

## API 参考

### Config

#### 构造函数

- `NewConfig(iotAccessId, iotSecretKey string) *Config`
  - 创建新的配置实例

#### 方法

- `UseDomestic() *Config`
  - 使用国内服务器 (`pulsar+ssl://iot-north-mq.heclouds.com:6651/`)
  
- `UseInternational() *Config`
  - 使用国际服务器 (`pulsar+ssl://203.142.111.134:11006/`)
  
- `WithSubscriptionName(name string) *Config`
  - 设置自定义订阅名称
  
- `WithBrokerUrl(url string) *Config`
  - 设置自定义 Broker URL

### ChinaMobileIoT

#### 构造函数

- `NewChinaMobileIoT(config *Config) *ChinaMobileIoT`
  - 创建 IoT 客户端实例

#### 方法

- `StartConsumer(handler MessageHandler) error`
  - 启动消息消费者
  
- `StopConsumer() error`
  - 停止消息消费者
  
- `IsConsumerRunning() bool`
  - 检查消费者是否正在运行

### MessageHandler

```go
type MessageHandler func(message *PulsarMessage) error
```

消息处理函数类型。

### PulsarMessage

```go
type PulsarMessage struct {
    MessageID     string  // 消息ID
    PublishTime   int64   // 发布时间（毫秒时间戳）
    Payload       string  // 原始负载（JSON 字符串）
    RawData       []byte  // 原始数据（字节数组）
    DecryptedData string  // 解密后的数据
}
```

### ConfigLoader

#### 构造函数

- `NewConfigLoader(v *viper.Viper) *ConfigLoader`
  - 创建配置加载器

#### 方法

- `LoadConfig(profile string) (*Config, error)`
  - 从配置文件加载指定配置
  
- `CreateIoT(profile string) (*ChinaMobileIoT, error)`
  - 从配置文件创建 IoT 客户端

## 配置说明

### 服务器地址

| 区域 | URL |
|------|-----|
| 国内 | `pulsar+ssl://iot-north-mq.heclouds.com:6651/` |
| 国际 | `pulsar+ssl://203.142.111.134:11006/` |

### 认证说明

SDK 使用中国移动自定义的认证方法 `iot-auth`：

1. 对 `secretKey` 进行 SHA256 哈希
2. 将 `accessId` 和哈希结果拼接后再次 SHA256 哈希
3. 取第二次哈希结果的第 5-20 位作为密码
4. 构造 JSON token: `{"tenant":"<accessId>","password":"<password>"}`

### 消息格式

接收到的消息为 JSON 格式：

```json
{
  "data": "base64加密数据",
  "superMsg": 0,
  "pv": "1.0",
  "t": 1698400000000,
  "sign": "签名"
}
```

SDK 会自动解密 `data` 字段，解密密钥为 `secretKey[8:24]`。

## 测试

### 运行单元测试

```bash
# 运行所有测试
go test -v ./app/helper/org/chinamobile/...

# 运行指定测试
go test -v ./app/helper/org/chinamobile/... -run TestIoTAuthentication

# 查看代码覆盖率
go test -v ./app/helper/org/chinamobile/... -cover

# 生成覆盖率报告
go test -v ./app/helper/org/chinamobile/... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### 集成测试

集成测试默认被跳过，需要真实的凭证和网络连接。

要运行集成测试，修改测试文件中的 `t.Skip()` 并提供真实凭证：

```go
func TestIntegrationExample(t *testing.T) {
    // t.Skip("...") // 注释掉这行
    
    iotAccessId := "real-access-id"
    iotSecretKey := "real-secret-key"
    
    // ... 测试代码
}
```

## 常见问题

### Q: 认证失败怎么办？

A: 请检查：
1. accessId 和 secretKey 是否正确
2. 网络是否能连接到 Pulsar 服务器
3. 服务器地址是否正确（国内/国际）

### Q: 消息解密失败？

A: 消息使用 AES-128-CBC 加密，密钥为 `secretKey[8:24]`。如果解密失败：
1. 检查 secretKey 是否正确
2. 检查 secretKey 长度是否 >= 24

### Q: 如何处理消息积压？

A: 
1. 增加消费者实例
2. 优化消息处理逻辑
3. 使用异步处理
4. 调整订阅类型（当前为 Failover）

### Q: 支持哪些订阅类型？

A: 当前默认使用 `Failover` 类型。可以在 `consumer.go` 中修改为其他类型：
- `Exclusive`: 独占
- `Shared`: 共享
- `KeyShared`: 按 Key 共享

## 性能建议

1. **批量处理**: 在 handler 中收集多个消息后批量处理
2. **异步处理**: 使用 goroutine 异步处理耗时操作
3. **连接池**: 复用数据库连接等资源
4. **监控**: 添加指标监控消息处理速度和失败率

## 故障排查

### 启用日志

Pulsar Go 客户端使用 logrus，可以设置日志级别：

```go
import "github.com/sirupsen/logrus"

logrus.SetLevel(logrus.DebugLevel)
```

### 常见错误

1. **`connection error`**: 网络连接失败，检查网络和服务器地址
2. **`Failed to authenticate`**: 认证失败，检查凭证
3. **`context deadline exceeded`**: 超时，增加超时时间

## 更新日志

- **v1.0.0** (2025-10-27)
  - 初始版本
  - 从 Java 项目迁移
  - 支持消息消费
  - 支持 AES 解密
  - 完整的单元测试

## 贡献

欢迎提交 Issue 和 Pull Request！

## 许可证

与主项目相同


