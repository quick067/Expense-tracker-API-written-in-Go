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
	"net/http"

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
	newService := service.NewAuthService(newUR, cfg.JWTSecret)
	newHandler := handlers.NewAuthHandler(newService)

	r := gin.Default()
	v1 := r.Group("/v1")
	v1.POST("/auth/register", newHandler.RegisterHandler)
	v1.POST("/auth/login", newHandler.LoginHandler)

	protected := v1.Group("/")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.GET("/profile", func(c *gin.Context) {
		user_id, _ := c.Get("user_id")
		c.JSON(http.StatusOK, gin.H{"user_id": user_id})
	})
	
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}

}