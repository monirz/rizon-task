package main

import (
	"database/sql"
	"log"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/monirz/goreact/backend/config"
	"github.com/monirz/goreact/backend/handlers"
	"github.com/monirz/goreact/backend/sqlite"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Load .env file (optional, won't fail if not present)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.NewConfig()

	db, err := sql.Open("sqlite3", cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Initialize schema
	if err := sqlite.InitSchema(db); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	s := handlers.NewServer(db)
	s.Config = cfg

	s.Run()
}
