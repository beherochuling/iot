package iot

type Home struct {
	BaseModel
	Title   string `xorm:"varchar(100) not null index" json:"title"`
	Address string `xorm:"text" json:"address"`
}

func (Home) TableName() string {
	return "iot_home"
}
