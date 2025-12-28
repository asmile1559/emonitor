package storage

import (
	"log"

	"github.com/asmile1559/emonitor/pkg/storage/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB(dsn string) {
	var err error
	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	err = DB.AutoMigrate(&models.PowerUsageModel{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	err = DB.AutoMigrate(&models.TokenModel{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
}
