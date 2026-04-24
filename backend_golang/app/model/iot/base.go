package iot

import "time"

type BaseModel struct {
	ID        uint      `xorm:"pk autoincr" json:"id"`
	CreatedAt time.Time `xorm:"created" json:"created_at"`
	UpdatedAt time.Time `xorm:"updated" json:"updated_at"`
	DeletedAt *time.Time `xorm:"deleted" json:"deleted_at,omitempty"`
}

type JSONData map[string]interface{}
