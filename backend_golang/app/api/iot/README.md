# IoT API 模块

## 概述
本模块为IoT系统提供了完整的API接口，包括用户管理、设备管理、设备日志、自动化规则等功能。

## 目录结构
```
app/
├── model/iot/          # 数据模型
│   ├── base.go         # 基础模型
│   ├── user.go         # 用户模型
│   ├── home.go         # 家庭模型
│   ├── room.go         # 房间模型
│   ├── device.go       # 设备模型
│   ├── device_log.go   # 设备日志模型
│   ├── automation.go   # 自动化规则模型
│   ├── system_log.go   # 系统日志模型
│   └── user_home.go    # 用户家庭关联模型
├── service/iot/        # 服务层
│   ├── base.go         # 基础服务
│   ├── user_service.go # 用户服务
│   ├── home_service.go # 家庭服务
│   ├── device_service.go # 设备服务
│   ├── device_log_service.go # 设备日志服务
│   └── automation_service.go # 自动化服务
└── api/iot/           # API层
    ├── base.go        # 基础API
    ├── user_api.go    # 用户API
    ├── device_api.go  # 设备API
    ├── device_log_api.go # 设备日志API
    ├── automation_api.go # 自动化API
    └── router.go      # 路由配置
```

## API 端点

### 用户管理 (Users)
- `POST /api/iot/users` - 创建用户
- `GET /api/iot/users` - 获取用户列表
- `GET /api/iot/users/:id` - 获取用户详情
- `GET /api/iot/users/email?email=xxx` - 根据邮箱获取用户
- `PUT /api/iot/users/:id` - 更新用户
- `DELETE /api/iot/users/:id` - 删除用户

### 设备管理 (Devices)
- `POST /api/iot/devices` - 创建设备
- `GET /api/iot/devices` - 获取设备列表
- `GET /api/iot/devices/:id` - 获取设备详情
- `PUT /api/iot/devices/:id` - 更新设备
- `DELETE /api/iot/devices/:id` - 删除设备
- `PUT /api/iot/devices/:id/status` - 更新设备状态
- `GET /api/iot/devices/home/:homeId` - 获取家庭设备
- `GET /api/iot/devices/room/:roomId` - 获取房间设备
- `GET /api/iot/devices/type?type=xxx` - 根据类型获取设备

### 设备日志 (Device Logs)
- `POST /api/iot/device-logs` - 创建设备日志
- `GET /api/iot/device-logs/:id` - 获取日志详情
- `DELETE /api/iot/device-logs/:id` - 删除日志
- `GET /api/iot/device-logs/device/:deviceId` - 获取设备日志
- `GET /api/iot/device-logs/event-type?event_type=xxx` - 根据事件类型获取日志
- `GET /api/iot/device-logs/time-range?start_time=xxx&end_time=xxx` - 根据时间范围获取日志

### 自动化规则 (Automations)
- `POST /api/iot/automations` - 创建自动化规则
- `GET /api/iot/automations` - 获取规则列表
- `GET /api/iot/automations/:id` - 获取规则详情
- `PUT /api/iot/automations/:id` - 更新规则
- `DELETE /api/iot/automations/:id` - 删除规则
- `GET /api/iot/automations/home/:homeId` - 获取家庭规则
- `GET /api/iot/automations/enabled` - 获取启用的规则
- `PUT /api/iot/automations/:id/toggle` - 切换规则启用状态

## 数据模型

### 用户 (User)
- `id` - 主键
- `email` - 邮箱（唯一）
- `phone` - 电话
- `title` - 用户名称
- `password_hash` - 密码哈希

### 设备 (Device)
- `id` - 主键
- `room_id` - 房间ID（可选）
- `home_id` - 家庭ID
- `title` - 设备名称
- `type` - 设备类型（sensor/actuator/camera/switch/thermostat）
- `vendor` - 厂商
- `model` - 型号
- `status` - 状态（online/offline/error）
- `last_seen` - 最后在线时间
- `metadata` - 元数据（JSON）

### 设备日志 (DeviceLog)
- `id` - 主键
- `device_id` - 设备ID
- `event_type` - 事件类型（state_change/sensor_data/error）
- `value` - 日志值（JSON）
- `timestamp` - 时间戳

### 自动化规则 (Automation)
- `id` - 主键
- `home_id` - 家庭ID
- `title` - 规则标题
- `description` - 规则描述
- `trigger_condition` - 触发条件（JSON）
- `action` - 执行动作（JSON）
- `enabled` - 是否启用

## 使用示例

### 注册路由
```go
import "beesoft.ink/application/charge/app/api/iot"

// 在主路由中注册
iot.RegisterRoutes(app)
```

### 创建用户
```bash
curl -X POST http://localhost:9403/api/iot/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "title": "测试用户",
    "password_hash": "hashed_password"
  }'
```

### 创建设备
```bash
curl -X POST http://localhost:9403/api/iot/devices \
  -H "Content-Type: application/json" \
  -d '{
    "home_id": 1,
    "title": "客厅温度传感器",
    "type": "sensor",
    "vendor": "小米",
    "model": "温度传感器",
    "status": "online"
  }'
```

## 注意事项
1. 所有API都遵循RESTful设计原则
2. 支持分页查询（page, limit参数）
3. 使用软删除模式（deleted_at字段）
4. JSON字段用于存储复杂数据结构
5. 所有时间字段使用UTC时间戳
