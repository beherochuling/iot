package iot

type Automation struct {
	BaseModel
	HomeID           uint     `xorm:"not null index" json:"home_id"`
	Title            string   `xorm:"varchar(100) not null" json:"title"`
	Description      string   `xorm:"text" json:"description,omitempty"`
	TriggerCondition JSONData `xorm:"json not null" json:"trigger_condition"`
	Action           JSONData `xorm:"json not null" json:"action"`
	Enabled          bool     `xorm:"tinyint(1) not null index default 1" json:"enabled"`
}

func (Automation) TableName() string {
	return "iot_automation"
}
