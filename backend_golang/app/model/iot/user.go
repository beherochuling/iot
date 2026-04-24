package iot

type User struct {
	BaseModel
	Email        string `xorm:"varchar(255) not null unique" json:"email"`
	Phone        string `xorm:"varchar(20)" json:"phone"`
	Title        string `xorm:"varchar(100)" json:"title"`
	PasswordHash string `xorm:"varchar(255) not null" json:"-"`
}

func (User) TableName() string {
	return "iot_user"
}
