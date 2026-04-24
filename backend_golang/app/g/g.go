package g

import (
	"fmt"
	"sync"

	"github.com/spf13/viper"
	"xorm.io/xorm"

	// _ "github.com/lib/pq"
	_ "github.com/go-sql-driver/mysql"
)

var (
	once sync.Once
	db   *xorm.Engine
)

func DB() *xorm.Engine {
	once.Do(func() {
		db = InitDatabase()
	})

	return db
}
func DB2() *xorm.Engine {
	once.Do(func() {
		db = InitDatabase2()
	})

	return db
}

func InitDatabase() *xorm.Engine {
	config := viper.GetStringMapString("database")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", config["user"], config["pass"], config["host"], config["port"], config["name"])

	db, err := xorm.NewEngine("mysql", dsn)
	if err != nil {
		panic(err)
	}
	defer func(engine *xorm.Engine) {
		err := engine.Close()
		if err != nil {
			panic(err)
		}
	}(db)

	// #### 迁移
	// err = db.Sync2(new(common.Category))
	// if err != nil {
	// 	panic(err)
	// }

	return db
}
func InitDatabase2() *xorm.Engine {
	config := viper.GetStringMapString("database")
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", config["user"], config["pass"], config["host"], config["port"], config["name"])

	db, err := xorm.NewEngine("mysql", dsn)
	if err != nil {
		panic(err)
	}
	defer func(engine *xorm.Engine) {
		err := engine.Close()
		if err != nil {
			panic(err)
		}
	}(db)

	// #### 迁移
	// err = db.Sync2(new(common.Category))
	// if err != nil {
	// 	panic(err)
	// }

	return db
}
