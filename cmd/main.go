package main

import (
	"context"
	"expense-tracker/internal/config"
	"expense-tracker/internal/server"
	"expense-tracker/internal/storage"
	"expense-tracker/pkg/logger"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// @title Expense Tracker API
// @version 1.0
// @description API service for tracking finances
// @host localhost:8080
// @BasePath /v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()
	logger.Init()
	defer logger.Log.Sync()

	db, err := storage.NewDBConnection(cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)
	if err != nil {
		log.Fatalf("Error connecting to db: %s", err)
	}

	server := server.NewServer(db, *cfg)
	quitc := make(chan os.Signal, 1)
	signal.Notify(quitc, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := server.RunServer(); err != nil {
			log.Fatalf("Error running server: %v", err)
		}
	}()

	<-quitc
	log.Printf("Shutting down the server...")

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()

	if err := server.ShutdownGracefully(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
