package service

import (
	"expense-tracker/internal/models"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"testing"
)

type TransactionMock struct {
	mock.Mock
}

func (tm *TransactionMock) CreateTransaction(transaction *models.Transaction) error {
	args := tm.Called(transaction)

	return args.Error(0)
}
func (tm *TransactionMock) GetTransactionsByUserID(userID uint, limit, offset int) ([]models.Transaction, error) {
	return nil, nil
}
func (tm *TransactionMock) GetTransactionsStatByPeriod(startDate, endDate time.Time, userID uint) ([]models.CategoryStat, error) {
	return nil, nil
}

func (tm *TransactionMock) GetDailyStat(startDate, endDate time.Time, userID uint) ([]models.DailyStat, error) {
	args := tm.Called(startDate, endDate, userID)

	var dailyStat []models.DailyStat
	if args.Get(0) != nil {
		dailyStat = args.Get(0).([]models.DailyStat)
	}

	return dailyStat, args.Error(1)
}

func TestTransactionService_CreateTransaction(t *testing.T) {
	type testCase struct {
		testName      string
		inputType     string
		inputSum      decimal.Decimal
		inputCategory string
		userID        uint
		mockResponse  func(s *TransactionMock, transaction models.Transaction)
		expecterErr   error
	}
	tests := []testCase{
		{
			testName:      "Success",
			inputType:     "Expense",
			inputSum:      decimal.NewFromFloat(10.01),
			inputCategory: "Grocery",
			userID:        1,
			mockResponse: func(s *TransactionMock, transaction models.Transaction) {
				s.On("CreateTransaction", mock.MatchedBy(func(t *models.Transaction) bool {
					return t.Type == transaction.Type && t.Sum.Equal(transaction.Sum) && t.Category == transaction.Category
				})).Return(nil)
			},
			expecterErr: nil,
		},
		{
			testName:      "Wrong type",
			inputType:     "Subsciption",
			inputSum:      decimal.NewFromFloat(10.01),
			inputCategory: "Entertainment",
			userID:        1,
			mockResponse: func(s *TransactionMock, transaction models.Transaction) {

			},
			expecterErr: ErrInvalidTransactionType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			mockRepo := new(TransactionMock)
			tt.mockResponse(mockRepo, models.Transaction{Sum: tt.inputSum, Category: tt.inputCategory, Type: models.TransactionType(tt.inputType), UserID: tt.userID})
			service := NewTransactionService(mockRepo)
			err := service.CreateTransaction(tt.inputSum, tt.inputType, tt.inputCategory, tt.userID)
			if tt.expecterErr != nil {
				assert.ErrorIs(t, err, tt.expecterErr)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestTransactionService_GetDailyStat(t *testing.T) {
	type testCase struct {
		testName     string
		inputStart   string
		inputEnd     string
		userID       uint
		mockResponse func(s *TransactionMock, start, end string, uid uint)
		expectedErr  error
	}

	tests := []testCase{
		{
			testName:   "test",
			inputStart: "2026-10-01",
			inputEnd:   "2026-10-05",
			userID:     1,
			mockResponse: func(s *TransactionMock, start, end string, uid uint) {
				expectedStart, _ := time.Parse("2006-01-02", start)
				parsedEnd, _ := time.Parse("2006-01-02", end)
				expectedEnd := parsedEnd.Add(time.Hour * 24).Add(-1 * time.Second)
				s.On("GetDailyStat", expectedStart, expectedEnd, uid).Return(nil, nil)
			},
		},
		{
			testName:   "empty dates",
			inputStart: "",
			inputEnd:   "",
			userID:     1,
			mockResponse: func(s *TransactionMock, start, end string, uid uint) {
				s.On("GetDailyStat",
					mock.MatchedBy(func(t time.Time) bool {
						return !t.IsZero()
					}),
					mock.MatchedBy(func(t time.Time) bool {
						return !t.IsZero()
					}),
					uid).Return(nil, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			mockRepo := new(TransactionMock)
			tt.mockResponse(mockRepo, tt.inputStart, tt.inputEnd, tt.userID)
			service := NewTransactionService(mockRepo)
			_, err := service.GetDailyStat(tt.userID, tt.inputStart, tt.inputEnd)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			mockRepo.AssertExpectations(t)
		})
	}
}
