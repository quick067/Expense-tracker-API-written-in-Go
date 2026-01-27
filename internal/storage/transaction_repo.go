package storage

import (
	"expense-tracker/internal/models"
	"fmt"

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

func (tr *TransactionRepo) GetTransactionsByUserID(userID uint) ([]models.Transaction, error) {
	foundTransactions := []models.Transaction{}
	result := tr.db.Where("user_id = ?", userID).Find(&foundTransactions)
	if result.Error != nil {
		return nil, fmt.Errorf("error selecting transactions: %w", result.Error)
	}
	return foundTransactions, nil
}
