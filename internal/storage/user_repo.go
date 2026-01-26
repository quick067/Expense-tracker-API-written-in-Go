package storage

import (
	"errors"
	"expense-tracker/internal/models"
	"fmt"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

type UserRepo struct{
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo{
	return &UserRepo{
		db: db,
	}
}

func (ur *UserRepo) CreateUser(user *models.User) error {
	result := ur.db.Create(user)
	if result.Error != nil{
		if errors.Is(result.Error, gorm.ErrDuplicatedKey){
			return fmt.Errorf("%w", ErrUserAlreadyExists)
		}
		return fmt.Errorf("error inserting values: %w", result.Error)
	}
	return nil
}

func (ur *UserRepo) GetUser(email string) (*models.User, error){
	user := models.User{}
	result := ur.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound){
			return nil, fmt.Errorf("%w", ErrUserNotFound)
		}
		return nil, fmt.Errorf("error selecting user: %w", result.Error)
	}
	return &user, nil 
}