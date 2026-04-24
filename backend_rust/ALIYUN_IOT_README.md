# 阿里云物联网平台 Rust 后端接入文档

## 概述

本文档介绍如何在 Rust 后端项目中接入阿里云物联网平台，实现：
1. **设备通过 MQTT 上报数据到阿里云物联网平台**
2. **阿里云物联网平台通过 AMQP 推送消息到后端服务**
3. **后端订阅 AMQP 队列接收设备消息**

## 架构说明

```
┌─────────────┐      MQTT       ┌──────────────────────┐      AMQP      ┌──────────────┐
│   设备端     │ ───────────────►│  阿里云物联网平台     │ ──────────────►│  Rust 后端    │
│  (Device)   │                 │  (Aliyun IoT Hub)   │                │  (Backend)   │
└─────────────┘                 └──────────────────────┘                └──────────────┘
```

### 数据流向

1. **设备 → 云端 (D2C)**: 设备通过 MQTT 协议连接到阿里云物联网平台，发布传感器数据或状态信息
2. **云端 → 应用 (C2A)**: 阿里云物联网平台通过规则引擎将消息转发到 AMQP 队列，后端服务消费该队列

## 环境配置

### 1. 添加依赖

在 `Cargo.toml` 中添加以下依赖（已自动添加）：

```toml
[dependencies]
# Aliyun IoT dependencies
rumqttc = "0.24"  # MQTT client for Aliyun IoT Platform
lapin = "2.5"     # AMQP 0-9-1 client for Aliyun IoT AMQP subscription
hmac = "0.12"
base64 = "0.21"
urlencoding = "2.1"
```

### 2. 配置环境变量

创建 `.env` 文件，添加以下配置：

```bash
# ==================== 阿里云 IoT 基础配置 ====================

# 产品密钥（从阿里云 IoT 控制台获取）
ALIYUN_IOT_PRODUCT_KEY=your_product_key

# 产品密钥（从阿里云 IoT 控制台获取）
ALIYUN_IOT_PRODUCT_SECRET=your_product_secret

# 设备名称（在阿里云 IoT 控制台创建设备时指定）
ALIYUN_IOT_DEVICE_NAME=your_device_name

# 设备密钥（从阿里云 IoT 控制台获取）
ALIYUN_IOT_DEVICE_SECRET=your_device_secret

# 阿里云区域 ID（如：cn-shanghai, cn-hangzhou, cn-beijing 等）
ALIYUN_IOT_REGION_ID=cn-shanghai

# ==================== AMQP 订阅配置 ====================

# RAM Access Key（需要在阿里云 RAM 控制台创建）
ALIYUN_AMQP_ACCESS_KEY=your_ram_access_key

# RAM Access Key Secret
ALIYUN_AMQP_ACCESS_KEY_SECRET=your_ram_access_key_secret

# 消费组 ID（在阿里云 IoT 控制台 - 服务端订阅中创建）
ALIYUN_AMQP_GROUP_ID=GID_your_group_id

# （可选）自定义 MQTT Client ID，不设置则自动生成
ALIYUN_IOT_MQTT_CLIENT_ID=
```

## 阿里云 IoT 控制台配置步骤

### 步骤 1: 创建产品和设备

1. 登录 [阿里云 IoT 控制台](https://iot.console.aliyun.com/)
2. 进入「公共实例」或您购买的实例
3. 点击「产品」→「创建产品」
   - 选择适合的产品类型（如：智能设备）
   - 数据格式选择 JSON
   - 联网方式选择 WiFi 或其他
4. 产品创建成功后，记录 **ProductKey** 和 **ProductSecret**
5. 进入产品详情页，点击「设备」→「添加设备」
   - 填写设备名称
   - 创建成功后，记录 **DeviceName** 和 **DeviceSecret**

### 步骤 2: 定义物模型（可选但推荐）

1. 在产品详情页，点击「功能定义」
2. 添加需要的功能点，例如：
   - 属性：温度、湿度等
   - 事件：报警、故障等
   - 服务：重启、配置等

### 步骤 3: 配置服务端订阅（AMQP）

1. 在产品详情页，点击「服务端订阅」
2. 点击「编辑消息类型」，勾选需要订阅的消息类型：
   - 设备上报消息
   - 设备状态变化通知
   - 设备生命周期变更
   - 等等...
3. 点击「创建消费组」
   - 填写消费组名称（如：backend_consumer_group）
   - 系统会生成 **Group ID**（格式：GID_xxx）
   - 记录这个 Group ID

### 步骤 4: 创建 RAM 用户并授权

1. 登录 [RAM 访问控制控制台](https://ram.console.aliyun.com/)
2. 创建 RAM 用户
   - 勾选「编程访问」
   - 记录生成的 **AccessKey ID** 和 **AccessKey Secret**
3. 为 RAM 用户授权
   - 搜索并授予 `AliyunIOTFullAccess` 权限
   - 或者创建自定义权限策略，仅授予必要的 AMQP 相关权限

## 代码使用示例

### 1. 初始化配置

```rust
use beesoft_tokio::aliyun_iot::{AliyunIotConfig, MqttClientWrapper, AmqpConsumer};

// 从环境变量加载配置
let config = AliyunIotConfig::from_env()
    .expect("Failed to load Aliyun IoT configuration");

println!("MQTT Broker: {}", config.get_mqtt_broker_url());
println!("AMQP Endpoint: {}", config.get_amqp_url());
```

### 2. 设备端：通过 MQTT 上报数据

```rust
use serde_json::json;

// 创建 MQTT 客户端
let mqtt_client = MqttClientWrapper::new(config.clone())
    .await
    .expect("Failed to create MQTT client");

// 订阅云端命令主题（接收来自云端的指令）
mqtt_client.subscribe_to_commands().await?;

// 方式一：发布原始设备数据
let payload = json!({
    "id": "12345",
    "version": "1.0",
    "params": {
        "temperature": 25.5,
        "humidity": 60
    },
    "method": "thing.event.property.post"
});
mqtt_client.publish_device_data(&payload.to_string()).await?;

// 方式二：使用便捷方法发布属性更新
let properties = json!({
    "temperature": 25.5,
    "humidity": 60
});
mqtt_client.publish_property_update(&properties).await?;

// 方式三：发布事件
let event_params = json!({
    "errorCode": "E001",
    "errorMessage": "Temperature sensor malfunction"
});
mqtt_client.publish_event("alarm", &event_params).await?;
```

### 3. 服务端：通过 AMQP 订阅设备消息

```rust
use tokio::sync::mpsc;
use beesoft_tokio::aliyun_iot::{AmqpConsumer, IotMessage};

// 创建消息通道
let (tx, mut rx) = mpsc::channel::<IotMessage>(100);

// 创建 AMQP 消费者
let amqp_consumer = AmqpConsumer::new(config.clone())
    .await
    .expect("Failed to create AMQP consumer");

// 获取消费组对应的队列名称
// 队列名称格式：${groupId}_${regionId}_mqtt_${productKey}
let queue_name = format!(
    "{}_{}_mqtt_{}",
    config.amqp_group_id,
    config.region_id,
    config.product_key
);

// 启动消费循环（在后台任务中运行）
let consumer_config = config.clone();
tokio::spawn(async move {
    amqp_consumer.start_consuming(&queue_name, tx)
        .await
        .expect("AMQP consumption failed");
});

// 处理接收到的消息
while let Some(message) = rx.recv().await {
    println!("收到设备消息:");
    println!("  设备：{}/{}", message.product_key, message.device_name);
    println!("  类型：{}", message.message_type);
    println!("  数据：{:?}", message.data);
    
    // 在这里处理业务逻辑
    // 例如：保存到数据库、触发告警、更新设备状态等
}
```

### 4. 完整集成示例

在 `main.rs` 中集成 MQTT 和 AMQP：

```rust
mod aliyun_iot;

use aliyun_iot::{AliyunIotConfig, MqttClientWrapper, AmqpConsumer};
use tokio::sync::mpsc;

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    dotenv::dotenv().ok();
    tracing_subscriber::fmt().init();

    // 加载配置
    let config = AliyunIotConfig::from_env()?;

    // 创建消息通道
    let (tx, mut rx) = mpsc::channel::<aliyun_iot::IotMessage>(100);

    // 启动 AMQP 消费者
    let amqp_config = config.clone();
    let queue_name = format!(
        "{}_{}_mqtt_{}",
        amqp_config.amqp_group_id,
        amqp_config.region_id,
        amqp_config.product_key
    );
    
    tokio::spawn(async move {
        match AmqpConsumer::new(amqp_config).await {
            Ok(consumer) => {
                if let Err(e) = consumer.start_consuming(&queue_name, tx).await {
                    tracing::error!("AMQP consumer error: {:?}", e);
                }
            }
            Err(e) => {
                tracing::error!("Failed to create AMQP consumer: {:?}", e);
            }
        }
    });

    // 如果需要模拟设备上报，可以创建 MQTT 客户端
    // let mqtt_client = MqttClientWrapper::new(config.clone()).await?;
    // mqtt_client.publish_property_update(&json!({"temperature": 25.5})).await?;

    // 启动 HTTP 服务器等其他服务
    // ...

    // 处理接收到的 IoT 消息
    while let Some(message) = rx.recv().await {
        tracing::info!(
            "Received IoT message from {}/{}: {:?}",
            message.product_key,
            message.device_name,
            message.data
        );
        
        // 业务处理逻辑
        // save_to_database(&message).await;
        // trigger_alerts(&message).await;
    }

    Ok(())
}
```

## 消息格式说明

### 设备上报消息格式（物模型标准）

```json
{
  "id": "123456789",
  "version": "1.0",
  "params": {
    "temperature": 25.5,
    "humidity": 60
  },
  "method": "thing.event.property.post"
}
```

### AMQP 接收到的消息格式

```json
{
  "messageId": "abc123xyz",
  "messageType": "device_event",
  "timestamp": 1699999999999,
  "productKey": "your_product_key",
  "deviceName": "your_device_name",
  "data": {
    "id": "123456789",
    "version": "1.0",
    "params": {
      "temperature": 25.5,
      "humidity": 60
    },
    "method": "thing.event.property.post"
  }
}
```

## 常用 Topic 列表

### 设备端使用的 Topic

| 用途 | Topic 格式 | QoS |
|------|-----------|-----|
| 属性上报 | `/sys/${productKey}/${deviceName}/thing/event/property/post` | 1 |
| 事件上报 | `/sys/${productKey}/${deviceName}/thing/event/${eventId}/post` | 1 |
| 服务响应 | `/sys/${productKey}/${deviceName}/thing/service/${serviceId}/reply` | 1 |
| 订阅云端命令 | `/sys/${productKey}/${deviceName}/thing/service/invoke` | 1 |
| 订阅属性设置 | `/sys/${productKey}/${deviceName}/thing/service/property/set` | 1 |

## 常见问题排查

### 1. MQTT 连接失败

**可能原因：**
- 签名错误：检查 deviceSecret 是否正确
- ClientID 格式错误：确保包含 securemode 和 timestamp 参数
- 网络问题：检查是否能访问阿里云 IoT  endpoint

**解决方法：**
```rust
// 打印调试信息
tracing::info!("Client ID: {}", config.get_mqtt_client_id());
tracing::info!("Username: {}", config.get_mqtt_username());
tracing::info!("Broker: {}", config.get_mqtt_broker_url());
```

### 2. AMQP 连接失败

**可能原因：**
- RAM 权限不足：确保 RAM 用户有 IoT 相关权限
- 消费组未创建：在 IoT 控制台创建消费组
- 队列名称错误：队列名称格式必须正确

**解决方法：**
- 检查 RAM 用户的 AccessKey 和权限
- 确认消费组已在 IoT 控制台创建并启用了消息类型

### 3. 收不到消息

**可能原因：**
- 服务端订阅未配置：检查是否在产品详情页配置了服务端订阅
- 消息类型未勾选：确保勾选了需要订阅的消息类型
- 队列名称不匹配：确认队列名称与消费组对应

## 安全建议

1. **密钥管理**
   - 不要将密钥硬编码在代码中
   - 使用环境变量或密钥管理服务
   - 定期轮换 AccessKey

2. **TLS 加密**
   - 生产环境务必使用 SSL/TLS 连接（amqps:// 和 ssl://）
   - 配置正确的 CA 证书

3. **权限最小化**
   - 为 RAM 用户配置最小必要权限
   - 使用策略限制访问范围

## API 参考

### `AliyunIotConfig`

配置结构体，包含所有连接参数。

**方法：**
- `from_env()` - 从环境变量加载配置
- `get_mqtt_client_id()` - 获取 MQTT 客户端 ID
- `get_mqtt_broker_url()` - 获取 MQTT  broker 地址
- `get_amqp_url()` - 获取 AMQP 连接地址
- `get_mqtt_username()` - 获取 MQTT 用户名

### `MqttClientWrapper`

MQTT 客户端封装。

**方法：**
- `new(config)` - 创建新客户端
- `subscribe_to_commands()` - 订阅云端命令
- `publish_device_data(payload)` - 发布设备数据
- `publish_property_update(properties)` - 发布属性更新
- `publish_event(event_id, params)` - 发布事件

### `AmqpConsumer`

AMQP 消费者封装。

**方法：**
- `new(config)` - 创建新消费者
- `create_consumer(queue_name)` - 创建消费者句柄
- `start_consuming(queue_name, sender)` - 开始消费消息
- `is_connected()` - 检查连接状态

### `IotMessage`

AMQP 消息结构体。

**字段：**
- `message_id` - 消息 ID
- `message_type` - 消息类型
- `timestamp` - 时间戳
- `product_key` - 产品密钥
- `device_name` - 设备名称
- `data` - 消息数据（JSON）

## 下一步

1. 根据实际业务需求扩展消息处理逻辑
2. 实现设备状态管理和持久化
3. 添加消息重试和错误处理机制
4. 实现云端向设备下发命令的功能
5. 集成监控和告警系统

## 参考链接

- [阿里云 IoT 平台文档](https://help.aliyun.com/product/30520.html)
- [MQTT 接入指南](https://help.aliyun.com/document_detail/73742.html)
- [服务端订阅 AMQP](https://help.aliyun.com/document_detail/101009.html)
- [签名算法说明](https://help.aliyun.com/document_detail/73743.html)
