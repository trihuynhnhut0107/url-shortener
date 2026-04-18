package db

import (
	"log"
	"time"
	"url-shortener/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitPostgres(dsn string) (*gorm.DB, error) {
	var db *gorm.DB
	var err error

	// Retry loop for Docker sync
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			sqlDB, _ := db.DB()
			if pingErr := sqlDB.Ping(); pingErr == nil {
				log.Println("Successfully connected to Postgres!")
				break
			}
		}
		log.Printf("Waiting for Postgres... (Attempt %d/5)\n", i+1)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&models.URL{}); err != nil {
		return nil, err
	}

	return db, nil
}
