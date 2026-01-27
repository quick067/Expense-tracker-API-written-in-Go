package service

import (
	"errors"
	"expense-tracker/internal/models"
	"expense-tracker/internal/storage"
	"fmt"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidTransactionType = errors.New("Invalid transaction type")
)

type TransactionService struct {
	repo *storage.TransactionRepo
}

func NewTransactionService(repo *storage.TransactionRepo) *TransactionService {
	return &TransactionService{
		repo: repo,
	}
}

func (ts *TransactionService) CreateTransaction(sum decimal.Decimal, transactionType, category string, user_id uint) error {
	if transactionType != "Income" && transactionType != "Expense" {
		return fmt.Errorf("%w", ErrInvalidTransactionType)
	}

	newTransaction := models.Transaction{
		Sum: sum,
		Type: models.TransactionType(transactionType),
		Category: category,
		UserID: user_id,
	}

	if err := ts.repo.CreateTransaction(&newTransaction); err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}
	return nil
}

func (ts *TransactionService) GetAllTransactions(userID uint) ([]models.Transaction, error) {
	transactions, err := ts.repo.GetTransactionsByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return transactions, nil
}