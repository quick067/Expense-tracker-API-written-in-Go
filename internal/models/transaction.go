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
	ID        uint            `json:"id"`
	Sum       decimal.Decimal `json:"sum"`
	Type      TransactionType `json:"type"`
	Category  string          `json:"category"`
	UserID    uint            `json:"user_id"`
	CreatedAt time.Time      `json:"created_at"`
}
