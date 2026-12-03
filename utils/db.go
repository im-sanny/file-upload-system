package utils

import (
	"FUS/models"
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Location of the SQLite file. A structural constant, not configuration.
const dbPath = "./data/db.sqlite"

func SetupDB() error {
	fmt.Println("Connecting to db...")

	// SQLite will create the file, but not the directory holding it.
	if dir := filepath.Dir(dbPath); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create db directory: %w", err)
		}
	}

	dsn := "file:" + dbPath + "?_foreign_keys=on&_busy_timeout=5000"

	var err error
	DB, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// SQLite supports a single writer. Serializing connections avoids
	// "database is locked" under concurrent requests.
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := DB.AutoMigrate(&models.User{}, &models.File{}); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	fmt.Println("Connected to db successfully")
	return nil
}
