package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"myapp/src/config"
)

func Connect(cfg config.Config) *gorm.DB {
	db, err := gorm.Open(postgres.Open(cfg.DBUrl), &gorm.Config{})
	if  err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	log.Fatal("Database connection successful")
	return db
};