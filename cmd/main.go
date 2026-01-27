package main

import (
	"expense-tracker/internal/config"
	"expense-tracker/internal/server"
	"expense-tracker/internal/storage"
	"log"
)

func main() {
	cfg := config.Load()

	db, err := storage.NewDBConnection(cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort) 
	if err != nil {
		log.Fatalf("Error connecting to db: %s", err)
	}
	
	server := server.NewServer(db, *cfg)
	if err := server.RunServer(); err != nil {
		log.Fatalf("Error running server: %v", err)
	}
}