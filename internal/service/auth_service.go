package service

import (
	"errors"
	"fmt"
	"time"

	"expense-tracker/internal/models"
	"expense-tracker/internal/storage"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserRepo interface {
	CreateUser(user *models.User) error
	GetUser(email string) (*models.User, error)
}

type AuthService struct {
	repo      UserRepo
	JWTSecret string
}

func NewAuthService(repo UserRepo, secretKey string) *AuthService {
	return &AuthService{
		repo:      repo,
		JWTSecret: secretKey,
	}
}

func (as *AuthService) RegisterUser(name, email, password string) error {
	hashedPasswd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("error hashing password")
	}
	newUser := models.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPasswd),
	}

	if err := as.repo.CreateUser(&newUser); err != nil {
		if errors.Is(err, storage.ErrUserAlreadyExists) {
			return fmt.Errorf("%w", ErrUserAlreadyExists)
		}
		return fmt.Errorf("error creating user: %w", err)
	}
	return nil
}

func (as *AuthService) LoginUser(email, password string) (string, error) {
	user, err := as.repo.GetUser(email)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			return "", fmt.Errorf("%w", ErrUserNotFound)
		}
		return "", fmt.Errorf("storage error: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("%w", ErrInvalidCredentials)
	}

	claims := jwt.MapClaims{"user_id": user.ID, "exp": time.Now().Add(time.Hour * 2).Unix()}
	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := newToken.SignedString([]byte(as.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("error creating token")
	}
	return tokenString, nil
}
