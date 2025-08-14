package db

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(dsn string) *gorm.DB {
	gcfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Info)}
	database, err := gorm.Open((postgres.Open(dsn)), gcfg)
	if err != nil { log.Fatalf("failed to connect database: %v", err) }
	return database
}