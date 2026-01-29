package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"expense-tracker/internal/models"
	"expense-tracker/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type TransactionService interface {
	CreateTransaction(sum decimal.Decimal, transactionType, category string, user_id uint) error
	GetAllTransactions(userID uint, page, limit int) ([]models.Transaction, error)
	GetMonthlyStats(userID uint, year, month int) ([]models.CategoryStat, error)
	GetAllTimeStats(userID uint) ([]models.CategoryStat, error)
	GetDailyStat(userID uint, startDate, endDate string) ([]models.DailyStat, error)
}

type TransactionHandler struct {
	service TransactionService
}

func NewTransactionHandler(service TransactionService) *TransactionHandler {
	return &TransactionHandler{
		service: service,
	}
}

type CreateTransactionRequest struct {
	Sum      decimal.Decimal `json:"sum" binding:"required"`
	Type     string          `json:"type" binding:"required"`
	Category string          `json:"category" binding:"required"`
}

func getUserIDFromCtx(c *gin.Context) (*uint, error) {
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

// @Summary Handler for create a transaction
// @Tags Transactions
// @Accept json
// @Produce json
// @Param input body CreateTransactionRequest true "Transaction info"
// @Security BearerAuth
// @Success 201 {object} map[string]string
// @Router /transactions [post]
func (th *TransactionHandler) Create(c *gin.Context) {
	createTransactionReq := CreateTransactionRequest{}
	if err := c.ShouldBind(&createTransactionReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := th.service.CreateTransaction(createTransactionReq.Sum, createTransactionReq.Type, createTransactionReq.Category, *userID); err != nil {
		if errors.Is(err, service.ErrInvalidTransactionType) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "created"})
}

// @Summary Handler for get all transactions list
// @Description Returns list of transactions sorted chronologically (newest first). Used for history feed
// @Tags Transactions
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Items per page (default 10)"
// @Success 200 {array} map[string]interface{}
// @Router /transactions [get]
func (th *TransactionHandler) GetAll(c *gin.Context) {
	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pageStr := c.Query("page")
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		page = 1
	}
	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 10
	}

	transactions, err := th.service.GetAllTransactions(*userID, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"transactions": transactions})
}

// @Summary Handler for get a monthly stats
// @Tags Transactions
// @Security BearerAuth
// @Produce json
// @Param month query int true "Month number (1-12)"
// @Param year query int true "Year (e.g. 2026)"
// @Success 200 {array} map[string]interface{}
// @Router /transactions/stats/month [get]
func (th *TransactionHandler) GetMonthlyStats(c *gin.Context) {
	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	year, err := strconv.Atoi(c.Query("year"))
	if err != nil {
		year = time.Now().Year()
	}

	month, err := strconv.Atoi(c.Query("month"))
	if err != nil {
		month = int(time.Now().Month())
	}
	stats, err := th.service.GetMonthlyStats(*userID, year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"monthly stats": stats})
}

// @Summary Handler for get spending summary by category
// @Description Returns total spend amount by category (sorted by amount desc). Used for charts.
// @Tags Transactions
// @Security BearerAuth
// @Produce json
// @Success 200 {array} map[string]interface{}
// @Router /transactions/stats/all [get]
func (th *TransactionHandler) GetCategorySummary(c *gin.Context) {
	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	stats, err := th.service.GetAllTimeStats(*userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"all time stats": stats})
}

// @Summary Handler for get a daily stats
// @Tags Transactions
// @Security BearerAuth
// @Produce json
// @Param from query string true "Start date (YYYY-MM-dd)"
// @Param to query string true "End date (YYYY-MM-dd)"
// @Success 200 {array} map[string]interface{}
// @Router /transactions/stats/daily [get]
func (th *TransactionHandler) GetDailyStats(c *gin.Context) {
	userID, err := getUserIDFromCtx(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	from := c.Query("from")
	to := c.Query("to")

	stats, err := th.service.GetDailyStat(*userID, from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"daily stats": stats})
}
