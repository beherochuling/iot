package iot

import "time"

type SystemEventType string

const (
	SystemEventTypeUserAction     SystemEventType = "user_action"
	SystemEventTypeAutomationExec SystemEventType = "automation_exec"
	SystemEventTypeSecurity       SystemEventType = "security"
)

type SystemLog struct {
	BaseModel
	ID        uint64           `xorm:"pk autoincr" json:"id"`
	UserID    *uint            `xorm:"index" json:"user_id,omitempty"`
	HomeID    *uint            `xorm:"index" json:"home_id,omitempty"`
	EventType SystemEventType  `xorm:"enum('user_action','automation_exec','security') not null" json:"event_type"`
	Message   string           `xorm:"text not null" json:"message"`
	Metadata  JSONData         `xorm:"json" json:"metadata,omitempty"`
	Timestamp time.Time        `xorm:"timestamp index default CURRENT_TIMESTAMP" json:"timestamp"`
}

func (SystemLog) TableName() string {
	return "iot_system_log"
}
