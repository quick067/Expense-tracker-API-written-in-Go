package handlers

import (
	"errors"
	"net/http"

	"expense-tracker/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthService interface{
	RegisterUser(name, email, password string) error
	LoginUser(email, password string) (string, error)
}

type AuthHandler struct {
	service AuthService
}

func NewAuthHandler(service AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

type RegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"email,required"`
	Password string `json:"password" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}


// @Summary Handler for register a new user
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body RegisterRequest true "Account info"
// @Success 201 {object} map[string]string
// @Router /auth/register [post]
func (ah *AuthHandler) RegisterHandler(c *gin.Context) {
	registerReq := RegisterRequest{}
	if err := c.ShouldBind(&registerReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := ah.service.RegisterUser(registerReq.Name, registerReq.Email, registerReq.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "created"})
}

// @Summary Handler for login a user
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body LoginRequest true "Account info"
// @Success 200 {object} map[string]string
// @Router /auth/login [post]
func (ah *AuthHandler) LoginHandler(c *gin.Context) {
	loginReq := LoginRequest{}
	if err := c.ShouldBind(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return 
	}

	token, err := ah.service.LoginUser(loginReq.Email, loginReq.Password)
	if err != nil {
		if errors.Is(err, service.ErrUserNotFound){
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}
		if errors.Is(err, service.ErrInvalidCredentials){
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "token": token})
}