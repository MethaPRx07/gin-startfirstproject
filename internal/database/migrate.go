package database

import (
	"log"

	"github.com/gin-api/internal/models"
	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	log.Println("Running database migrations...")

	err := db.AutoMigrate(
		&models.Event{},
		&models.Task{},
	)
	if err != nil {
		return err
	}

	log.Println("Migrations completed successfully")
	return nil
}
