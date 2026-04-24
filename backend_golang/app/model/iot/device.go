package iot

import "time"

type DeviceType string

const (
	DeviceTypeSensor     DeviceType = "sensor"
	DeviceTypeActuator   DeviceType = "actuator"
	DeviceTypeCamera     DeviceType = "camera"
	DeviceTypeSwitch     DeviceType = "switch"
	DeviceTypeThermostat DeviceType = "thermostat"
)

type DeviceStatus string

const (
	DeviceStatusOnline  DeviceStatus = "online"
	DeviceStatusOffline DeviceStatus = "offline"
	DeviceStatusError   DeviceStatus = "error"
)

type Device struct {
	BaseModel
	RoomID   *uint        `xorm:"index" json:"room_id,omitempty"`
	HomeID   uint         `xorm:"not null index" json:"home_id"`
	Title    string       `xorm:"varchar(100) not null" json:"title"`
	Type     DeviceType   `xorm:"enum('sensor','actuator','camera','switch','thermostat') not null" json:"type"`
	Vendor   string       `xorm:"varchar(100)" json:"vendor"`
	Model    string       `xorm:"varchar(100)" json:"model"`
	Status   DeviceStatus `xorm:"enum('online','offline','error') not null index default 'offline'" json:"status"`
	LastSeen *time.Time   `xorm:"timestamp" json:"last_seen,omitempty"`
	Metadata JSONData     `xorm:"json" json:"metadata,omitempty"`
}

func (Device) TableName() string {
	return "iot_device"
}
