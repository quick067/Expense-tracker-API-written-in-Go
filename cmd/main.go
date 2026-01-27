package main

import (
	"expense-tracker/internal/config"
	"expense-tracker/internal/handlers"
	"expense-tracker/internal/middleware"

	// "expense-tracker/internal/models"
	"expense-tracker/internal/service"
	"expense-tracker/internal/storage"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := storage.NewDBConnection(cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort) 
	if err != nil {
		log.Fatalf("Error connecting to db: %s", err)
	}
	fmt.Println("Successfully connected!")
	newUR := storage.NewUserRepo(db) 
	newAService := service.NewAuthService(newUR, cfg.JWTSecret)
	newAHandler := handlers.NewAuthHandler(newAService)

	newTR := storage.NewTransactionRepo(db)
	newTService := service.NewTransactionService(newTR)
	newTHandler := handlers.NewTransactionHandler(newTService)

	r := gin.Default()
	v1 := r.Group("/v1")
	v1.POST("/auth/register", newAHandler.RegisterHandler)
	v1.POST("/auth/login", newAHandler.LoginHandler)

	protected := v1.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.POST("/transactions", newTHandler.Create)
	protected.GET("/transactions", newTHandler.GetAll)
	protected.GET("/transactions/stats", newTHandler.GetMonthlyStats)
	protected.GET("/transactions/stats/all", newTHandler.GetAllTimeStats)
	protected.GET("/transactions/stats/daily", newTHandler.GetDailyStat)
	
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}

}