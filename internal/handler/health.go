package handler

import (
    "context"
    "net/http"
    "time"

    "b/pkg/logger"

    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
    "gorm.io/gorm"
)

type HealthHandler struct {
    db     *gorm.DB
    redis  *redis.Client
    logger *logger.Logger
}

type HealthResponse struct {
    Status   string            `json:"status"`
    Time     time.Time         `json:"time"`
    Services map[string]string `json:"services"`
}

func NewHealthHandler(db *gorm.DB, redis *redis.Client, logger *logger.Logger) *HealthHandler {
    return &HealthHandler{
        db:     db,
        redis:  redis,
        logger: logger,
    }
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
    health := HealthResponse{
        Status:   "healthy",
        Time:     time.Now(),
        Services: make(map[string]string),
    }

    // Check PostgreSQL
    sqlDB, err := h.db.DB()
    if err != nil || sqlDB.Ping() != nil {
        health.Services["postgres"] = "unhealthy"
        health.Status = "unhealthy"
    } else {
        health.Services["postgres"] = "healthy"
    }

    // Check Redis
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    if err := h.redis.Ping(ctx).Err(); err != nil {
        health.Services["redis"] = "unhealthy"
        health.Status = "unhealthy"
    } else {
        health.Services["redis"] = "healthy"
    }

    statusCode := http.StatusOK
    if health.Status == "unhealthy" {
        statusCode = http.StatusServiceUnavailable
    }

    c.JSON(statusCode, health)
}
