package database

import (
	"b/internal/config"
	"crypto/tls"
	"log"
	"strings"

	redis "github.com/redis/go-redis/v9"
)

func NewRedisConnection(cfg *config.Config) *redis.Client {
	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Printf("Warning: Error parsing Redis URL: %v", err)
		// Continue with default options if parsing fails
		opt = &redis.Options{
			Addr: "localhost:6379",
		}
	}

	// Enable TLS for Upstash Redis connections or if SSL parameter is present
	if strings.Contains(cfg.RedisURL, "upstash.io") || strings.Contains(cfg.RedisURL, "ssl=true") {
		opt.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	return redis.NewClient(opt)
}
