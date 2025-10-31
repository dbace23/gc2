package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"library/model"
)

func New(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	// AutoMigrate
	if err := db.AutoMigrate(&model.User{}, &model.Author{}, &model.Genre{}, &model.Book{}, &model.Loan{}); err != nil {
		log.Fatal(err)
	}
	return db
}
