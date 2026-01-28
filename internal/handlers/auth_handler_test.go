package handlers

import (
	"expense-tracker/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type AuthMock struct {
	mock.Mock
}

func (am *AuthMock) RegisterUser(name, email, password string) error {
	args := am.Called(name, email, password)

	return args.Error(0)
}
func (am *AuthMock) LoginUser(email, password string) (string, error) {
	args := am.Called(email, password)

	return args.String(0), args.Error(1)
}

func TestAuthHandler_Login(t *testing.T) {
	type testCase struct {
		testName         string
		reqBody          string
		mockResponse     func(s *AuthMock)
		expectedCode     int
		expectedRespBody string
	}
	tests := []testCase{
		{
			testName: "Success",
			reqBody:  `{"email": "test@gmail.com", "password": "testPassword"}`,
			mockResponse: func(s *AuthMock) {
				s.On("LoginUser", "test@gmail.com", "testPassword").Return("test_token", nil)
			},
			expectedCode:     http.StatusOK,
			expectedRespBody: `{"status": "ok", "token": "test_token"}`,
		},
		{
			testName: "Invalid password",
			reqBody:  `{"email": "test@gmail.com", "password": "testPassword"}`,
			mockResponse: func(s *AuthMock) {
				s.On("LoginUser", "test@gmail.com", "testPassword").Return("", service.ErrInvalidCredentials)
			},
			expectedCode:     http.StatusUnauthorized,
			expectedRespBody: `{"error": "invalid email or password"}`,
		},
		{
			testName: "Empty passwod",
			reqBody:  `{"email": "test@gmail.com", "password": ""}`,
			mockResponse: func(s *AuthMock) {

			},
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: `{"error":"Key: 'LoginRequest.Password' Error:Field validation for 'Password' failed on the 'required' tag"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			mockService := new(AuthMock)
			tt.mockResponse(mockService)
			testReq := httptest.NewRequest("POST", "/", strings.NewReader(tt.reqBody))
			testReq.Header.Set("Content-Type", "application/json")
			c.Request = testReq

			testHandler := NewAuthHandler(mockService)
			testHandler.LoginHandler(c)

			assert.Equal(t, tt.expectedCode, recorder.Code)
			assert.JSONEq(t, tt.expectedRespBody, recorder.Body.String())

			mockService.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Register(t *testing.T) {
	type testCase struct {
		testName         string
		reqBody          string
		mockResponse     func(s *AuthMock)
		expectedCode     int
		expectedRespBody string
	}
	tests := []testCase{
		{
			testName: "Success",
			reqBody:  `{"name": "Test", "email": "test@gmail.com", "password": "testPassword"}`,
			mockResponse: func(s *AuthMock) {
				s.On("RegisterUser", "Test", "test@gmail.com", "testPassword").Return(nil)
			},
			expectedCode:     http.StatusCreated,
			expectedRespBody: `{"status": "created"}`,
		},
		{
			testName: "Empty password",
			reqBody:  `{"name": "Test", "email": "test@gmail.com", "password": ""}`,
			mockResponse: func(s *AuthMock) {

			},
			expectedCode:     http.StatusBadRequest,
			expectedRespBody: `{"error":"Key: 'RegisterRequest.Password' Error:Field validation for 'Password' failed on the 'required' tag"}`,
		},
		{
			testName: "User already exists",
			reqBody:  `{"name": "Test", "email": "test@gmail.com", "password": "testPassword"}`,
			mockResponse: func(s *AuthMock) {
				s.On("RegisterUser", "Test", "test@gmail.com", "testPassword").Return(service.ErrUserAlreadyExists)
			},
			expectedCode:     http.StatusConflict,
			expectedRespBody: `{"error": "user already exists"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)

			mockService := new(AuthMock)
			tt.mockResponse(mockService)
			testReq := httptest.NewRequest("POST", "/", strings.NewReader(tt.reqBody))
			testReq.Header.Set("Content-Type", "application/json")
			c.Request = testReq

			testHandler := NewAuthHandler(mockService)
			testHandler.RegisterHandler(c)

			assert.Equal(t, tt.expectedCode, recorder.Code)
			assert.JSONEq(t, tt.expectedRespBody, recorder.Body.String())

			mockService.AssertExpectations(t)
		})
	}
}
