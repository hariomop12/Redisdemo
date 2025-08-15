package services

import (
	"context"
	"encoding/json"
	"time"

	"b/pkg/logger"

	redis "github.com/redis/go-redis/v9"
)

type PubSubService struct {
	client *redis.Client
	logger *logger.Logger
}

func NewPubSubService(client *redis.Client, logger *logger.Logger) *PubSubService {
	return &PubSubService{
		client: client,
		logger: logger,
	}
}

func (s *PubSubService) PublishUserEvent(channel string, data map[string]interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	ctx := context.Background()

	redisCmd := s.client.Publish(ctx, channel, jsonData)
	if err := redisCmd.Err(); err != nil {
		return err
	}

	return nil
}

func (s *PubSubService) StartUserEventListener(ctx context.Context) {
	pubsub := s.client.Subscribe(ctx, "user.updated", "user.created", "user.deleted")
	defer pubsub.Close()
	s.logger.Info("Starting user event listener...")
	for {
		select {
		case <-ctx.Done():
			s.logger.Info("User event listener stopped.")
			return
		default:
			msg, err := pubsub.ReceiveMessage(ctx)
			if err != nil {
				s.logger.Error("Error receiving message: ", err)
				time.Sleep(time.Second)
				continue
			}
			s.logger.Info("Received message: ", msg)
			s.handleUserEvent(msg.Channel, msg.Payload)
		}
	}
}

func (s *PubSubService) handleUserEvent(channel, payload string) {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		s.logger.Error("Error unmarshalling message", "error", err)
		return
	}

	s.logger.Info("Received user event",
		"channel", channel,
		"data", data)

	// Handle different event types
	switch channel {
	case "user.updated":
		s.logger.Info("User profile updated", "user_id", data["user_id"])
	case "user.created":
		s.logger.Info("New user created", "user_id", data["user_id"])
	case "user.deleted":
		s.logger.Info("User deleted", "user_id", data["user_id"])
	}
}
