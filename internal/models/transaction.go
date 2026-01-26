package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type TransactionType string

const (
	Income  TransactionType = "Income"
	Expense TransactionType = "Expense"
)

type Transaction struct {
	ID        uint            `json:"id" gorm:"primaryKey"`
	Sum       decimal.Decimal `json:"sum" binding:"required"`
	Type      TransactionType `json:"type" binding:"required"`
	Category  string          `json:"category" binding:"required"`
	UserID    uint            `json:"user_id"`
	CreatedAt time.Time      `json:"created_at"`
}
