# readme

## 安装
```
cargo build
cargo run
```

## 技术栈
```
Tokio
    hyper
    tonic
    tower tower-http
Axum web 框架
SQLx sql 框架
chrono
serde serde_json
tracing tracing-subscriber
```

## 阿里云物联网平台集成

本项目已集成阿里云物联网平台，支持：
- **MQTT**: 设备端通过 MQTT 协议连接阿里云 IoT 平台，上报数据
- **AMQP**: 服务端通过 AMQP 协议订阅阿里云 IoT 平台推送的设备消息

详细文档请查看：[ALIYUN_IOT_README.md](./ALIYUN_IOT_README.md)

### 快速开始

1. 复制 `.env.example` 为 `.env`
2. 填写阿里云 IoT 相关配置（ProductKey、DeviceSecret 等）
3. 在代码中使用 `aliyun_iot` 模块：

```rust
use beesoft_tokio::aliyun_iot::{AliyunIotConfig, MqttClientWrapper, AmqpConsumer};

// 加载配置
let config = AliyunIotConfig::from_env().expect("Failed to load config");

// 创建 MQTT 客户端（用于设备端模拟或测试）
let mqtt_client = MqttClientWrapper::new(config.clone()).await?;

// 创建 AMQP 消费者（用于接收设备消息）
let amqp_consumer = AmqpConsumer::new(config.clone()).await?;
```

详细使用说明请参考完整文档。
