package iot

import "time"

type UserRole string

const (
	UserRoleOwner  UserRole = "owner"
	UserRoleAdmin  UserRole = "admin"
	UserRoleMember UserRole = "member"
)

type UserHome struct {
	UserID    uint     `xorm:"pk" json:"user_id"`
	HomeID    uint     `xorm:"pk" json:"home_id"`
	Role      UserRole `xorm:"enum('owner','admin','member') not null" json:"role"`
	CreatedAt time.Time `xorm:"created" json:"created_at"`
	DeletedAt *time.Time `xorm:"deleted" json:"deleted_at,omitempty"`
}

func (UserHome) TableName() string {
	return "iot_user_home"
}
