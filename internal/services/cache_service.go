package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"b/internal/models"

	redis "github.com/redis/go-redis/v9"
)

type CacheService struct {
	client *redis.Client
	ctx    context.Context
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{
		client: client,
		ctx:    context.Background(),
	}
}

func (s *CacheService) SetUser(user *models.User, expiration time.Duration) error {
	key := fmt.Sprintf("user:%d", user.ID)
	data, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return s.client.Set(s.ctx, key, data, expiration).Err()
}

func (s *CacheService) GetUser(userID uint) (*models.User, error) {
	key := fmt.Sprintf("user:%d", userID)
	data, err := s.client.Get(s.ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var user models.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *CacheService) DeleteUser(userID uint) error {
	key := fmt.Sprintf("user:%d", userID)
	return s.client.Del(s.ctx, key).Err()
}

func (s *CacheService) SetUsersPage(key string, users []models.User, total int64, expiration time.Duration) error {
	data := map[string]interface{}{
		"users": users,
		"total": total,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return s.client.Set(s.ctx, key, jsonData, expiration).Err()
}

func (s *CacheService) InvalidateUserCache(userID uint) error {
	pattern := fmt.Sprintf("user:%d", userID)
	return s.client.Del(s.ctx, pattern).Err()
}
