package storage

import (
	"expense-tracker/internal/models"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type TransactionRepo struct {
	db *gorm.DB
}

func NewTransactionRepo(db *gorm.DB) *TransactionRepo {
	return &TransactionRepo{
		db: db,
	}
}

func (tr *TransactionRepo) CreateTransaction(transaction *models.Transaction) error {
	result := tr.db.Create(transaction)
	if result.Error != nil {
		return fmt.Errorf("error inserting values: %w", result.Error)
	}
	return nil
}

func (tr *TransactionRepo) GetTransactionsByUserID(userID uint, limit, offset int) ([]models.Transaction, error) {
	foundTransactions := []models.Transaction{}
	result := tr.db.Where("user_id = ?", userID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&foundTransactions)
	if result.Error != nil {
		return nil, fmt.Errorf("error selecting transactions: %w", result.Error)
	}
	return foundTransactions, nil
}

func (tr *TransactionRepo) GetTransactionsStatByPeriod(startDate, endDate time.Time, userID uint) ([]models.CategoryStat, error) {
	categoryStatList := []models.CategoryStat{}
	result := tr.db.Table("transactions").
		Select("category, SUM(sum) as total_sum").
		Where("user_id = ?", userID).
		Where("type = ?", "Expense").
		Where("created_at <= ? AND created_at >= ?", endDate, startDate).
		Group("category").
		Order("total_sum DESC").
		Scan(&categoryStatList)

	if result.Error != nil {
		return nil, fmt.Errorf("error selecting transaction: %w", result.Error)
	}
	return categoryStatList, nil
}

func (tr *TransactionRepo) GetDailyStat(startDate, endDate time.Time, userID uint) ([]models.DailyStat, error) {
	dailyStats := []models.DailyStat{}
	result := tr.db.Table("transactions").
	Select("DATE(created_at) as date, SUM(sum) as total_sum").
	Where("user_id = ?", userID).
	Where("type = ?", "Expense").
	Where("created_at >= ? AND created_at <= ?", startDate, endDate).
	Group("DATE(created_at)").
	Order("DATE(created_at)").
	Scan(&dailyStats)

	if result.Error != nil {
		return nil, fmt.Errorf("error selecting transactions: %w", result.Error)
	}
	return dailyStats, nil
}
