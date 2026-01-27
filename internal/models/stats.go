package models

import "github.com/shopspring/decimal"

type CategoryStat struct {
	Category string          `json:"category"`
	Sum      decimal.Decimal `json:"sum" gorm:"column:total_sum"`
}

type DailyStat struct {
	Date string          `json:"date"`
	Sum  decimal.Decimal `json:"sum" gorm:"column:total_sum"`
}
