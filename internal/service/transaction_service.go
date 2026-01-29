package service

import (
	"errors"
	"expense-tracker/internal/models"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidTransactionType = errors.New("Invalid transaction type")
)

type TransactionRepo interface{
	CreateTransaction(transaction *models.Transaction) error
	GetTransactionsByUserID(userID uint, limit, offset int) ([]models.Transaction, error)
	GetTransactionsStatByPeriod(startDate, endDate time.Time, userID uint) ([]models.CategoryStat, error)
	GetDailyStat(startDate, endDate time.Time, userID uint) ([]models.DailyStat, error)
}

type TransactionService struct {
	repo TransactionRepo
}

func NewTransactionService(repo TransactionRepo) *TransactionService {
	return &TransactionService{
		repo: repo,
	}
}

func (ts *TransactionService) CreateTransaction(sum decimal.Decimal, transactionType, category string, user_id uint) error {
	typeLowerCase := strings.ToLower(strings.TrimSpace(transactionType))

	var dbTransactionType string

	switch typeLowerCase{
	case "income":
		dbTransactionType = "Income"
		if sum.LessThan(decimal.Zero){
			sum = sum.Abs()
		}
	case "expense":
		dbTransactionType = "Expense"
		if sum.GreaterThan(decimal.Zero){
			sum = sum.Neg()
		}
	default:
		return fmt.Errorf("%w", ErrInvalidTransactionType)
	}

	newTransaction := models.Transaction{
		Sum:      sum,
		Type:     models.TransactionType(dbTransactionType),
		Category: category,
		UserID:   user_id,
	}

	if err := ts.repo.CreateTransaction(&newTransaction); err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}
	return nil
}

func (ts *TransactionService) GetAllTransactions(userID uint, page, limit int) ([]models.Transaction, error) {
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	transactions, err := ts.repo.GetTransactionsByUserID(userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return transactions, nil
}

func (ts *TransactionService) GetMonthlyStats(userID uint, year, month int) ([]models.CategoryStat, error) {
	monthStart := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0).Add(time.Second * -1)

	stats, err := ts.repo.GetTransactionsStatByPeriod(monthStart, monthEnd, userID)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return stats, nil
}

func (ts *TransactionService) GetAllTimeStats(userID uint) ([]models.CategoryStat, error) {
	timeStart := time.Time{}
	timeNow := time.Now()

	stats, err := ts.repo.GetTransactionsStatByPeriod(timeStart, timeNow, userID)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return stats, nil
}

func (ts *TransactionService) GetDailyStat(userID uint, startDate, endDate string) ([]models.DailyStat, error) {
	var timeStart, timeEnd time.Time
	var err error
	if startDate == "" {
		timeStart = time.Now().AddDate(0, -1, 0)
	} else {
		timeStart, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, fmt.Errorf("error parsing time: %w", err)
		}
	}

	if endDate == "" {
		timeEnd = time.Now()
	} else {
		timeEnd, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, fmt.Errorf("error parsing time: %w", err)
		}
		timeEnd = timeEnd.Add(time.Hour * 24).Add(-1 * time.Second)
	}

	stats, err := ts.repo.GetDailyStat(timeStart, timeEnd, userID)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	return stats, nil
}
