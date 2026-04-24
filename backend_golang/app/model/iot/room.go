package iot

type RoomType string

const (
	RoomTypeLivingRoom RoomType = "living_room"
	RoomTypeBedroom    RoomType = "bedroom"
	RoomTypeKitchen    RoomType = "kitchen"
	RoomTypeBathroom   RoomType = "bathroom"
	RoomTypeOther      RoomType = "other"
)

type Room struct {
	BaseModel
	HomeID   uint     `xorm:"not null index" json:"home_id"`
	Title    string   `xorm:"varchar(100) not null" json:"title"`
	RoomType RoomType `xorm:"enum('living_room','bedroom','kitchen','bathroom','other')" json:"room_type"`
}

func (Room) TableName() string {
	return "iot_room"
}
