package utils

import (
	 
	"net/http"
	"b/internal/models"
	"github.com/gin-gonic/gin"
)

func SuccessResponse(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func ErrorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, models.APIResponse{
		Success: false,
		Message: "Error",
		Error:   message,
	})
}

func PaginatedResponse(c *gin.Context, data interface{}, page, limit int, total int64) {
    totalPages := int((total + int64(limit) - 1) / int64(limit))
    
    response := models.PaginatedResponse{
        Data:       data,
        Page:       page,
        Limit:      limit,
        TotalCount: total,
        TotalPages: totalPages,
    }

    c.JSON(http.StatusOK, models.APIResponse{
        Success: true,
        Message: "Data retrieved successfully",
        Data:    response,
    })
}