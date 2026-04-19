package settings

import (
	"log"

	"gorm.io/gorm"
)

func Migration(log *log.Logger, db *gorm.DB, entities []any) {
	err := db.AutoMigrate(entities...)
	if err != nil {
		log.Fatal("Failed to migrate: " + err.Error())
	}
}
