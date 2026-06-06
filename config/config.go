package config

import (
	"gin-demo/model"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := "gin_user:011110@tcp(127.0.0.1:3306)/gin_demo?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("error", err)
	}
	err = db.AutoMigrate(&model.User{})
	if err != nil {
		log.Fatal("data transmit error")
	}

	DB = db
}
