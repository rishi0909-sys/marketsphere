package services

import (
	"net/http"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/utils"
)

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	AccessToken string       `json:"access_token"`
	User        *models.User `json:"user"`
}

type AuthService interface {
	Register(input RegisterInput) (*AuthResponse, error)
	Login(input LoginInput) (*AuthResponse, error)
	GetCurrentUser(userID uuid.UUID) (*models.User, error)
}

type authService struct {
	userRepo   repositories.UserRepository
	jwtManager *utils.JWTManager
}

func NewAuthService(userRepo repositories.UserRepository, jwtManager *utils.JWTManager) AuthService {
	return &authService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (s *authService) Register(input RegisterInput) (*AuthResponse, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password

	if len(name) < 2 || len(name) > 120 {
		return nil, utils.NewAppError(http.StatusBadRequest, "name must be between 2 and 120 characters")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "invalid email address")
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, utils.NewAppError(http.StatusBadRequest, "password must be between 8 and 72 characters")
	}

	existing, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, utils.NewAppError(http.StatusConflict, "an account with this email already exists")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         models.RoleUser,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	token, err := s.jwtManager.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken: token,
		User:        user,
	}, nil
}

func (s *authService) Login(input LoginInput) (*AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "email and password are required")
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}
	if user == nil || !utils.CheckPassword(input.Password, user.PasswordHash) {
		return nil, utils.NewAppError(http.StatusUnauthorized, "invalid email or password")
	}

	token, err := s.jwtManager.GenerateToken(user)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken: token,
		User:        user,
	}, nil
}

func (s *authService) GetCurrentUser(userID uuid.UUID) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, utils.NewAppError(http.StatusNotFound, "user not found")
	}
	return user, nil
}
