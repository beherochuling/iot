package model

import (
	"time"
)

type Model struct {
	ID        uint      `xorm:"pk autoincr" json:"id"`
	CreatedAt time.Time `xorm:"created index" json:"created_at"`
	UpdatedAt time.Time `xorm:"updated index" json:"updated_at"`
	DeletedAt time.Time `xorm:"deleted index" json:"deleted_at"`
}

type Pagination struct {
	Page     int `json:"page" query:"page" default:"1"`
	PageSize int `json:"page_size" query:"page_size" default:"20"`
}
type Sorting struct {
	Order          string `json:"order" query:"order" default:"id"`
	OrderDirection bool   `json:"order_direction" query:"order_direction" default:"true"`
}
