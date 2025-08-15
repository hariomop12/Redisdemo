package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"b/internal/config"
	"b/internal/database"
	"b/internal/handler"
	"b/internal/handler/middleware"
	"b/internal/repositories"
	"b/internal/services"
	"b/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func main() {
	// Load environment variables
	// Try to load from different possible locations
	envLocations := []string{
		".env",                   // Current directory
		"../../.env",             // Project root when running from cmd/server
		"/workspaces/redis/.env", // Absolute path to project root
	}

	envLoaded := false
	for _, location := range envLocations {
		if err := godotenv.Load(location); err == nil {
			log.Printf("Loaded environment from %s", location)
			envLoaded = true
			break
		}
	}

	if !envLoaded {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize logger
	logger := logger.NewLogger()
	defer logger.Sync()

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize databases
	db, err := database.NewPostgresConnection(cfg)
	if err != nil {
		logger.Fatal("Failed to connect to PostgreSQL",
			"error", err)
	}

	rdb := database.NewRedisConnection(cfg)

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)

	// Initialize services
	cacheService := services.NewCacheService(rdb)
	pubsubService := services.NewPubSubService(rdb, logger)
	authService := services.NewAuthService(userRepo, cacheService, cfg)
	userService := services.NewUserService(userRepo, cacheService, pubsubService)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService, logger)
	userHandler := handler.NewUserHandler(userService, logger)
	healthHandler := handler.NewHealthHandler(db, rdb, logger)

	// Setup Gin
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(middleware.CorsMiddleware())

	// Routes
	setupRoutes(router, authHandler, userHandler, healthHandler, authService)

	// Start pub/sub listener
	go pubsubService.StartUserEventListener(context.Background())

	// Create server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server starting", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", "error", err)
		}
	}()

	// Graceful shutdown
	gracefulShutdown(server, logger, db, rdb)
}

func setupRoutes(router *gin.Engine, authHandler *handler.AuthHandler, userHandler *handler.UserHandler, healthHandler *handler.HealthHandler, authService *services.AuthService) {
	api := router.Group("/api/v1")

	// Health check
	api.GET("/health", healthHandler.HealthCheck)

	// Auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.GET("/profile", middleware.AuthMiddleware(authService), authHandler.GetProfile)
		auth.PUT("/profile", middleware.AuthMiddleware(authService), authHandler.UpdateProfile)
	}

	// User routes
	users := api.Group("/users")
	users.Use(middleware.AuthMiddleware(authService))
	{
		users.GET("", userHandler.GetUsers)
		users.GET("/:id", userHandler.GetUserByID)
	}
}

func gracefulShutdown(server *http.Server, logger *logger.Logger, db *gorm.DB, rdb *redis.Client) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", "error", err)
	}

	// Close database connections
	sqlDB, err := db.DB()
	if err == nil {
		sqlDB.Close()
	}
	rdb.Close()

	logger.Info("Server exited")
}
