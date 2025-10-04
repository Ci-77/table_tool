package common

import (
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var MysqlDB *gorm.DB

func MySqlInit() {
	// mysql的连接
	dsn := "root:20011224@tcp(127.0.0.1:3306)/boom?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.Default.LogMode(logger.Info),
		NamingStrategy:                           schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		log.Printf("mysql connect error:%v", err)
		return
	}
	
	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Minute * 30)

	MysqlDB = db
	log.Println("mysql connect success....")
}

func MySqlFini() {
	sqlDB, _ := MysqlDB.DB()
	err:=sqlDB.Close()
	if err!= nil {
		log.Printf("mysql close error:%v", err)
		return
	}
	log.Println("mysql close success....")
}