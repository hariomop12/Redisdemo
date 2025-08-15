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

	// Parse the Redis URL
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("❌ Error parsing Redis URL: %v", err)
	}

	// Create Redis client
	client := redis.NewClient(opt)
	defer client.Close()

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test connection with a PING command
	startTime := time.Now()
	result, err := client.Ping(ctx).Result()
	elapsed := time.Since(startTime)

	if err != nil {
		log.Fatalf("❌ Could not connect to Redis: %v", err)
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

	// Get some Redis stats
	info, err := client.Info(ctx, "keyspace").Result()
	if err != nil {
		log.Printf("⚠️ Could not get Redis info: %v", err)
	} else {
		fmt.Println("📊 Redis keyspace info:")
		fmt.Println(info)
	}

	// Check server info
	serverInfo, err := client.Info(ctx, "server").Result()
	if err != nil {
		log.Printf("⚠️ Could not get Redis server info: %v", err)
	} else {
		fmt.Println("🖥️ Redis server info:")
		fmt.Println(serverInfo)
	}

	// Delete test key
	_, err = client.Del(ctx, testKey).Result()
	if err != nil {
		log.Printf("⚠️ Could not delete test key: %v", err)
	} else {
		fmt.Printf("🗑️ Successfully deleted test key '%s'\n", testKey)
	}
}
