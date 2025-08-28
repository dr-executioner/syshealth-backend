package main

import (
	"os"
	"syshealth-backend/internal/server"
	"syshealth-backend/internal/store"
)

func main() {
	// Get DB path from env or default
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/monitor.db"
	}

	// Initialize DB
	store.InitDB(dbPath)

	// Start server
	srv := server.NewServer()
	srv.Run()
}
