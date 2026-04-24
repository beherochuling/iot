package iot

import "time"

type EventType string

const (
	EventTypeStateChange EventType = "state_change"
	EventTypeSensorData  EventType = "sensor_data"
	EventTypeError       EventType = "error"
)

type DeviceLog struct {
	BaseModel
	ID        uint64    `xorm:"pk autoincr" json:"id"`
	DeviceID  uint      `xorm:"not null index" json:"device_id"`
	EventType EventType `xorm:"enum('state_change','sensor_data','error') not null" json:"event_type"`
	Value     JSONData  `xorm:"json not null" json:"value"`
	Timestamp time.Time `xorm:"timestamp index default CURRENT_TIMESTAMP" json:"timestamp"`
}

func (DeviceLog) TableName() string {
	return "iot_device_log"
}
