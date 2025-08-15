package services

import (
	"errors"
	"time"

	"b/internal/config"
	"b/internal/models"
	"b/internal/repositories"
	"b/internal/utils"
)

type AuthService struct {
	userRepo     *repositories.UserRepository
	cacheService *CacheService
	config       *config.Config
}

func NewAuthService(userRepo *repositories.UserRepository, cacheService *CacheService, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		cacheService: cacheService,
		config:       cfg,
	}
}

func (s *AuthService) Register(req *models.UserRegisterRequest) (*models.User, error) {
	// Check if user already exists
	if _, err := s.userRepo.GetUserByEmail(req.Email); err == nil {
		return nil, errors.New("user already exists")
	}

	// Hash Password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Email:     req.Email,
		Username:  req.Username,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsActive:  true,
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(req *models.UserLoginRequest) (string, *models.User, error) {
	// Check if user exists
	user, err := s.userRepo.GetUserByEmail(req.Email)
	if err != nil {
		return "", nil, errors.New("invalid email or password")
	}

	// Check password
	if !utils.CheckPassword(req.Password, user.Password) {
		return "", nil, errors.New("invalid email or password")
	}
	// Generate JWT Token
	token, err := utils.GenerateJWT(user.ID, user.Email, s.config.JWTSecret, time.Duration(s.config.JWTExpiry)*time.Hour)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*models.User, error) {
	// Parse and validate JWT Token
	claims, err := utils.ValidateJWT(tokenString, s.config.JWTSecret)
	if err != nil {
		return nil, err
	}

	// Check if user exists in cache
	userID := claims.UserID

	// Try to get user from cache
	cachedUser, err := s.cacheService.GetUser(userID)
	if err == nil {
		return cachedUser, nil
	}

	// If not in cache, fetch from database
	user, err := s.userRepo.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	// Store user in cache for future requests (with 24h expiration)
	if err := s.cacheService.SetUser(user, 24*time.Hour); err != nil {
		return nil, err
	}

	return user, nil
}

