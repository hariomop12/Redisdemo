package middleware

import (
    "time"

    "b/pkg/logger"

    "github.com/gin-gonic/gin"
)

func LoggingMiddleware(logger *logger.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        startTime := time.Now()
        
        c.Next()
        
        endTime := time.Now()
        latency := endTime.Sub(startTime)

        logger.Info("HTTP Request",
            "method", c.Request.Method,
            "path", c.Request.URL.Path,
            "status", c.Writer.Status(),
            "latency", latency.String(),
            "ip", c.ClientIP(),
            "user_agent", c.Request.UserAgent(),
        )
    }
}