package database

import (
	"fmt"
	"user-crud/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "host=localhost user=postgres password=root dbname=usercrud port=5432 sslmode=disable"

	var err error

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Failed to connect database")
	}

	err = DB.AutoMigrate(&models.User{})
	if err != nil{
		panic ("Failed to migrate database")
	}

	fmt.Println("Database connected successfuly")
}
	