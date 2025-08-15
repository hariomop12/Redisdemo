package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Warning: .env file not found, using environment variables")
	}

	// Get Redis connection string from environment
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		log.Fatal("❌ REDIS_URL environment variable not set")
	}

	fmt.Println("🔄 Testing Redis connection...")

	// Set client options with more parameters
	// Parse the Redis URL
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("❌ Error parsing Redis URL: %v", err)
	}

	// Adjust options for better connection handling
	opt.MaxRetries = 3
	opt.MinRetryBackoff = time.Millisecond * 500
	opt.MaxRetryBackoff = time.Second * 3
	opt.DialTimeout = time.Second * 10
	opt.ReadTimeout = time.Second * 10
	opt.WriteTimeout = time.Second * 10
	opt.PoolTimeout = time.Second * 15

	// Create Redis client
	client := redis.NewClient(opt)
	defer client.Close()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Test connection with a PING command
	startTime := time.Now()
	result, err := client.Ping(ctx).Result()
	elapsed := time.Since(startTime)

	if err != nil {
		log.Printf("❌ Could not connect to Redis: %v", err)

		// Print connection details for debugging (mask password)
		maskedURL := maskPassword(redisURL)
		log.Printf("Redis URL: %s", maskedURL)

		// Try parsing the URL again to see if there's any issue
		parsedURL, parseErr := redis.ParseURL(redisURL)
		if parseErr != nil {
			log.Fatalf("❌ Failed to parse Redis URL: %v", parseErr)
		} else {
			log.Printf("Host: %s, Port: %d, Username: %s", parsedURL.Addr, parsedURL.DB, parsedURL.Username)
			log.Fatalf("🔍 Connection failed. Please check your Redis URL and network connection.")
		}
	}

	fmt.Printf("✅ Successfully connected to Redis! Response: %s\n", result)
	fmt.Printf("⏱️ Connection established in %v\n", elapsed)

	// Try to set and get a value
	testKey := "test:connection:" + fmt.Sprintf("%d", time.Now().Unix())
	testValue := "Connection successful at " + time.Now().Format(time.RFC3339)

	// Set value
	err = client.Set(ctx, testKey, testValue, 1*time.Minute).Err()
	if err != nil {
		log.Printf("⚠️ Could not set test value: %v", err)
	} else {
		fmt.Printf("📝 Successfully set test key '%s'\n", testKey)
	}

	// Get value
	val, err := client.Get(ctx, testKey).Result()
	if err != nil {
		log.Printf("⚠️ Could not get test value: %v", err)
	} else {
		fmt.Printf("📖 Successfully retrieved value: '%s'\n", val)
	}

	// Delete test key
	_, err = client.Del(ctx, testKey).Result()
	if err != nil {
		log.Printf("⚠️ Could not delete test key: %v", err)
	} else {
		fmt.Printf("🗑️ Successfully deleted test key '%s'\n", testKey)
	}
}

// maskPassword hides the password part of a URL
func maskPassword(url string) string {
	// Simple masking, not for all URL formats
	redisPrefix := "redis://"
	if len(url) > len(redisPrefix) {
		parts := []rune(url)
		inPassword := false
		foundAt := false
		for i := len(redisPrefix); i < len(parts); i++ {
			if parts[i] == ':' && !foundAt {
				inPassword = true
				continue
			}
			if parts[i] == '@' {
				inPassword = false
				foundAt = true
				continue
			}
			if inPassword {
				parts[i] = '*'
			}
		}
		return string(parts)
	}
	return "redis://****"
}
