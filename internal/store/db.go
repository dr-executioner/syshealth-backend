package store

import (
	"fmt"
	"log"
	"os"
	"syshealth-backend/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB initializes the SQLite database and runs migrations
func InitDB(dbPath string) {
	if dbPath == "" {
		dbPath = "./data/monitor.db"
	}

	// Ensure data directory exists
	if err := os.MkdirAll("./data", os.ModePerm); err != nil {
		log.Fatalf("failed to create data dir: %v", err)
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Run migrations
	if err := db.AutoMigrate(&model.MachineReport{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	DB = db
	fmt.Println("✅ Database initialized at", dbPath)
}
