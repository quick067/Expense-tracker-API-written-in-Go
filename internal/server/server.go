package server

import (
	"expense-tracker/internal/config"
	"expense-tracker/internal/handlers"
	"expense-tracker/internal/middleware"
	"expense-tracker/internal/service"
	"expense-tracker/internal/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	engine *gin.Engine
	db *gorm.DB 
	cfg config.Config
}

func NewServer(db *gorm.DB, cfg config.Config) *Server {
	engine := gin.Default()
	engine.Use(middleware.LoggerMiddleware())
	engine.Use(gin.Recovery())
	return &Server{
		engine: engine,
		db: db, 
		cfg: cfg,
	}
}

func (s *Server) RunServer() error {
	UserRepo := storage.NewUserRepo(s.db)
	TransactionRepo := storage.NewTransactionRepo(s.db)

	authService := service.NewAuthService(UserRepo, s.cfg.JWTSecret)
	transactionService := service.NewTransactionService(TransactionRepo)

	authHandler := handlers.NewAuthHandler(authService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	v1 := s.engine.Group("/v1")
	v1.POST("/auth/register", authHandler.RegisterHandler)
	v1.POST("/auth/login", authHandler.LoginHandler)

	protected := v1.Group("/")
	protected.Use(middleware.AuthMiddleware(s.cfg.JWTSecret))
	protected.POST("/transactions", transactionHandler.Create)
	protected.GET("/transactions", transactionHandler.GetAll)
	protected.GET("/transactions/stats/month", transactionHandler.GetMonthlyStats)
	protected.GET("/transactions/stats/all", transactionHandler.GetAllTimeStats)
	protected.GET("/transactions/stats/daily", transactionHandler.GetDailyStat)

	if err := s.engine.Run(s.cfg.ServerPort); err != nil {
		return err
	}
	return nil
}