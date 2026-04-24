package mqtt

import (
	"context"
	"fmt"
)

const (
	// #### 基础
	// OTA 升级

	AliyunTopicOtaInform   = "/ota/device/inform/%s/%s"          // 发布 设备上报固件升级信息
	AliyunTopicOtaUpgrade  = "/ota/device/upgrade/%s/%s"         // 订阅 固件升级信息下行
	AliyunTopicOtaProgress = "/ota/device/progress/%s/%s"        // 发布 设备上报固件升级进度
	AliyunTopicOtaFirmware = "/sys/%s/%s/thing/ota/firmware/get" // 发布 设备主动拉取固件升级信息

	// 设备标签

	AliyunTopicTagUpdate      = "/sys/%s/%s/thing/deviceinfo/update"       // 发布 设备上报标签数据
	AliyunTopicTagUpdateReply = "/sys/%s/%s/thing/deviceinfo/update_reply" // 订阅 云端响应标签上报
	AliyunTopicTagDelete      = "/sys/%s/%s/thing/deviceinfo/delete"       // 订阅 设备删除标签信息
	AliyunTopicTagDeleteReply = "/sys/%s/%s/thing/deviceinfo/delete_reply" // 发布 云端响应标签删除

	// 时钟同步

	AliyunTopicNtpRequest  = "/ext/ntp/%s/%s/request"  // 发布 NTP 时钟同步请求
	AliyunTopicNtpResponse = "/ext/ntp/%s/%s/response" // 订阅 NTP 时钟同步响应

	// 设备影子

	AliyunTopicShadowUpdate = "/shadow/update/%s/%s" // 发布 设备影子发布
	AliyunTopicShadowGet    = "/shadow/get/%s/%s"    // 订阅 设备接收影子变更

	// 配置更新

	AliyunTopicConfigPush     = "/sys/%s/%s/thing/config/push"      // 订阅 云端主动下推配置信息
	AliyunTopicConfigGet      = "/sys/%s/%s/thing/config/get"       // 发布 设备端查询配置信息
	AliyunTopicConfigGetReply = "/sys/%s/%s/thing/config/get_reply" // 订阅 云端响应配置信息

	// 广播

	AliyunTopicBroadcast = "/broadcast/a1dBPIlQGSc/${identifier}" // 订阅 广播 Topic，identifier 为用户自定义字符串

	// #### 物模型
	// 属性上报

	AliyunTopicPropertyPost      = "/sys/%s/%s/thing/event/property/post"       // 发布 设备属性上报
	AliyunTopicPropertyPostReply = "/sys/%s/%s/thing/event/property/post_reply" // 订阅 云端响应属性上报

	// 属性设置

	AliyunTopicPropertySet = "/sys/%s/%s/thing/service/property/set" // 订阅 设备属性设置

	// 事件上报

	AliyunTopicEventPost      = "/sys/%s/%s/thing/event/${tsl.event.identifier}/post"       // 发布 设备事件上报
	AliyunTopicEventPostReply = "/sys/%s/%s/thing/event/${tsl.event.identifier}/post_reply" // 订阅 云端响应事件上报

	// 服务调用

	AliyunTopicService      = "/sys/%s/%s/thing/service/${tsl.service.identifier}"       // 订阅 设备服务调用
	AliyunTopicServiceReply = "/sys/%s/%s/thing/service/${tsl.service.identifier}_reply" // 发布 设备端响应服务调用

	// #### 自定义
	// 用户

	AliyunTopicUserGet         = "/%s/%s/user/get"          //  订阅
	AliyunTopicUserUpdate      = "/%s/%s/user/update"       //  发布
	AliyunTopicUserUpdateError = "/%s/%s/user/update/error" //  发布
)

type AliyunConfig struct {
	Region     string // 区域
	Port       int    // 端口
	Password   string // 密码
	ProductKey string // 产品标识
	DeviceName string // 设备标识
}

func NewAliyunManager(ctx context.Context, cfg *AliyunConfig) *Manager {
	// timestamp := time.Now().UnixNano() / 1e6
	timestamp := 1756776232516

	return NewManager(ctx, &Config{
		Host:     fmt.Sprintf("%s.iot-as-mqtt.%s.aliyuncs.com", cfg.ProductKey, cfg.Region),
		Port:     cfg.Port,
		Username: fmt.Sprintf("%s&%s", cfg.DeviceName, cfg.ProductKey),
		Password: cfg.Password,
		ClientId: fmt.Sprintf("%s.%s|securemode=2,signmethod=hmacsha256,timestamp=%d|", cfg.ProductKey, cfg.DeviceName, timestamp),
	})
}
