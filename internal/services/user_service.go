package services

import (
	"fmt"
	"time"

	"b/internal/models"
	"b/internal/repositories"
)

type UserService struct {
	userRepo      *repositories.UserRepository
	cacheService  *CacheService
	pubsubService *PubSubService
}

func NewUserService(userRepo *repositories.UserRepository, cacheService *CacheService, pubsubService *PubSubService) *UserService {
	return &UserService{
		userRepo:      userRepo,
		cacheService:  cacheService,
		pubsubService: pubsubService,
	}
}

func (s *UserService) GetUsers(page, limit int) ([]models.User, int64, error) {
	offset := (page - 1) * limit

	// Try to get users from cache
	cacheKey := fmt.Sprintf("users:page:%d:limit:%d", page, limit)

	users, total, err := s.userRepo.GetUsers(limit, offset)
	if err != nil {
		return nil, 0, err
	}
	// Cache the results
	s.cacheService.SetUsersPage(cacheKey, users, total, 5*time.Minute)

	return users, total, nil
}

func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	// Try cache first
	user, err := s.cacheService.GetUser(id)
	if err != nil {
		// Get from database
		user, err = s.userRepo.GetUserByID(id)
		if err != nil {
			return nil, err
		}

		// Cache the user
		s.cacheService.SetUser(user, 15*time.Minute)
	}

	return user, nil
}

func (s *UserService) UpdateUser(id uint, req *models.UserUpdateRequest) (*models.User, error) {
	user, err := s.userRepo.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Username != "" {
		user.Username = req.Username
	}

	if err := s.userRepo.UpdateUser(user); err != nil {
		return nil, err
	}

	// Update cache
	s.cacheService.SetUser(user, 15*time.Minute)

	// Publish update event
	s.pubsubService.PublishUserEvent("user.updated", map[string]interface{}{
		"user_id": user.ID,
		"email":   user.Email,
		"action":  "profile_updated",
	})

	return user, nil
}
