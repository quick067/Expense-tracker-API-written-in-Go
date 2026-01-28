package handlers

import (
	"errors"
	"expense-tracker/internal/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type TransactionMock struct {
	mock.Mock
}

func (tm *TransactionMock) CreateTransaction(sum decimal.Decimal, transactionType, category string, userID uint) error {
	args := tm.Called(sum, transactionType, category, userID)

	return args.Error(0)
}

func (tm *TransactionMock) GetAllTransactions(userID uint, page, limit int) ([]models.Transaction, error) {
	return nil, nil
}
func (tm *TransactionMock) GetMonthlyStats(userID uint, year, month int) ([]models.CategoryStat, error) {
	return nil, nil
}
func (tm *TransactionMock) GetAllTimeStats(userID uint) ([]models.CategoryStat, error) {
	return nil, nil
}
func (tm *TransactionMock) GetDailyStat(userID uint, startDate, endDate string) ([]models.DailyStat, error) {
	return nil, nil
}

func TestTransactionHandler_Create(t *testing.T) {
	type testCase struct {
		testName         string
		requestBody      string
		mockResponse     func(s *TransactionMock)
		expectedCode     int
		expectedRespBody string
	}
	tests := []testCase{
		{
			testName:    "Success",
			requestBody: `{"sum": "100", "type": "Expense", "category": "Grocery"}`,
			mockResponse: func(s *TransactionMock) {
				s.On("CreateTransaction", mock.MatchedBy(func(d decimal.Decimal) bool {
					return d.Equal(decimal.NewFromFloat(100))
				}), "Expense", "Grocery", uint(1)).Return(nil)
			},
			expectedCode:     http.StatusCreated,
			expectedRespBody: `{"status": "created"}`,
		},
		{
			testName: "Invalid Input",
			requestBody: `{"sum": "error", "type": "Income", "category": "Sport"}`,
			mockResponse: func(s *TransactionMock) {

			},
			expectedCode: http.StatusBadRequest,
			expectedRespBody: `{"error": "error decoding string 'error': can't convert error to decimal: exponent is not numeric"}`,//?
		},
		{
			testName: "Service error",
			requestBody: `{"sum": "102", "type": "Expense", "category": "Grocery"}`,
			mockResponse: func(s *TransactionMock) {
				s.On("CreateTransaction", mock.MatchedBy(func(d decimal.Decimal) bool {
					return d.Equal(decimal.NewFromFloat(102))
				}), "Expense", "Grocery", uint(1)).Return(errors.New("database down"))
			},
			expectedCode: 500,
			expectedRespBody: `{"error": "internal server error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			mockService := new(TransactionMock)
			tt.mockResponse(mockService)
			testReq := httptest.NewRequest("POST", "/", strings.NewReader(tt.requestBody))
			testReq.Header.Set("Content-Type", "application/json")
			c.Request = testReq

			c.Set("user_id", float64(1))
			testHandler := NewTransactionHandler(mockService)
			testHandler.Create(c)

			assert.Equal(t, tt.expectedCode, recorder.Code)
			assert.JSONEq(t, tt.expectedRespBody, recorder.Body.String())

			mockService.AssertExpectations(t)
		})
	}
}
