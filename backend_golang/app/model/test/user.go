package test

type User struct {
	ID        int64 `xorm:"pk autoincr"`
	Name      string
	CreatedAt int `xorm:"created"`
	DeletedAt int `xorm:"deleted"`
}

func (r *User) BeforeInsert() {
	r.CreatedAt = int(time.Now().Unix())
}

func (r *User) BeforeDelete() {
	r.DeletedAt = int(time.Now().Unix())
}

func (r *User) AfterSet(colName string, _ xorm.Cell) {
	if colName == "created_at" {
	}
	if colName == "deleted_at" {
	}
}
