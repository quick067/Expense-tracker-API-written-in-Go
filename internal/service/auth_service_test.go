package service

import (
	"expense-tracker/internal/models"
	"expense-tracker/internal/storage"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"testing"
)

type UserRepoMock struct {
	mock.Mock
}

func (rm *UserRepoMock) CreateUser(user *models.User) error {
	args := rm.Called(user)
	return args.Error(0)
}

func (rm *UserRepoMock) GetUser(email string) (*models.User, error) {
	args := rm.Called(email)

    var user *models.User
    if args.Get(0) != nil {
        user = args.Get(0).(*models.User)
    }

	return user, args.Error(1)
}

func TestAuthService_RegisterUser(t *testing.T) {
	type RegisterTableTests struct {
		testName      string
		inputUser     models.User
		inputPassword string
		mockResponse  func(s *UserRepoMock, user models.User)
		expectedErr   error
	}

	tests := []RegisterTableTests{
		{
			testName:      "Success",
			inputUser:     models.User{Name: "test", Email: "test@gmail.com"},
			inputPassword: "testPasswd",
			mockResponse: func(s *UserRepoMock, user models.User) {
				s.On("CreateUser", mock.MatchedBy(func(u *models.User) bool {
					return u.Email == user.Email && u.Name == user.Name
				})).Return(nil)
			},
			expectedErr: nil,
		},
		{
			testName:      "User already exists",
			inputUser:     models.User{Name: "test", Email: "test@gmail.com"},
			inputPassword: "testPasswd",
			mockResponse: func(s *UserRepoMock, user models.User) {
				s.On("CreateUser", mock.Anything).Return(storage.ErrUserAlreadyExists)
			},
			expectedErr: ErrUserAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			mockRepo := new(UserRepoMock)
			tt.mockResponse(mockRepo, tt.inputUser)
			service := NewAuthService(mockRepo, "testKey")
			err := service.RegisterUser(tt.inputUser.Name, tt.inputUser.Email, tt.inputPassword)
			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestAuthService_LoginUser(t *testing.T) {
	type LoginTableTest struct {
		testName      string
		inputEmail    string
		inputPassword string
		mockResponse  func(s *UserRepoMock, email string)
		expectedErr   error
		wantToken     bool
	}

	tests := []LoginTableTest{
        {
            testName: "Success",
            inputEmail: "test@gmail.com",
            inputPassword: "testPassword",
            mockResponse: func(s *UserRepoMock, email string) {
                hash, _ := bcrypt.GenerateFromPassword([]byte("testPassword"), bcrypt.DefaultCost)
                user := models.User{Name: "testUser", Email: "test@gmail.com", Password: string(hash)}
                s.On("GetUser", email).Return(&user, nil)
            },
            expectedErr: nil,
            wantToken: true,
        },
        {
            testName: "User not found",
            inputEmail: "test@gmail.com",
            inputPassword: "testPassword",
            mockResponse: func(s *UserRepoMock, email string) {
                s.On("GetUser", email).Return(nil, storage.ErrUserNotFound)
            },
            expectedErr: ErrUserNotFound,
            wantToken: false,
        },
        {
            testName: "Wrong password",
            inputEmail: "test@gmail.com",
            inputPassword: "WrongTestPassword",
            mockResponse: func(s *UserRepoMock, email string) {
                hash, _ := bcrypt.GenerateFromPassword([]byte("correctTestPassword"), bcrypt.DefaultCost)
                user := models.User{Name: "testUser", Email: "test@gmail.com", Password: string(hash)}
                s.On("GetUser", email).Return(&user, nil)
            },
            expectedErr: ErrInvalidCredentials,
            wantToken: false,
        },
    }

    for _, tt := range tests {
        t.Run(tt.testName, func(t *testing.T) {
            mockRepo := new(UserRepoMock)
            tt.mockResponse(mockRepo, tt.inputEmail)
            service := NewAuthService(mockRepo, "testKey")

            token, err := service.LoginUser(tt.inputEmail, tt.inputPassword)

            if tt.expectedErr != nil {
                assert.ErrorIs(t, err, tt.expectedErr)
            } else {
                assert.NoError(t, err)
                if tt.wantToken == true{
                   assert.NotEmpty(t, token)
                }
            }

            mockRepo.AssertExpectations(t)
        })
    }
}
