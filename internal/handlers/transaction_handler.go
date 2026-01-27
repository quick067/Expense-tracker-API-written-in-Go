package handlers

import (
	"expense-tracker/internal/service"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type TransactionHandler struct {
	service *service.TransactionService
}

func NewTransactionHandler(service *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		service: service,
	}
}

type CreateTransactionRequest struct {
	Sum      decimal.Decimal `json:"sum" binding:"required"`
	Type     string          `json:"type" binding:"required"`
	Category string          `json:"category" binding:"required"`
}

func getUserIDFromCtx(c *gin.Context) (*uint, error){
	anyUserID, ok := c.Get("user_id")
	if !ok {
		return nil, fmt.Errorf("token parsing failed")
	}
	floatUserID, ok := anyUserID.(float64)
	if !ok {
		return nil, fmt.Errorf("user id is not a number")
	}
	userID := uint(floatUserID)
	return &userID, nil
}

func (th *TransactionHandler) Create(c *gin.Context) {
	createTransactionReq := CreateTransactionRequest{}
	if err := c.ShouldBind(&createTransactionReq); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := th.service.CreateTransaction(createTransactionReq.Sum, createTransactionReq.Type, createTransactionReq.Category, *userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "created"})
}

func (th *TransactionHandler) GetAll(c *gin.Context){
	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return 
	}

	transactions, err := th.service.GetAllTransactions(*userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return 
	}
	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}