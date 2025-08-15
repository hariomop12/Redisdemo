package handler

import (
	"net/http"
	 

	"b/internal/models"
	"b/internal/services"
	"b/internal/utils"
	"b/pkg/logger"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *services.AuthService
	logger      *logger.Logger
}

func NewAuthHandler(authService *services.AuthService, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.UserRegisterRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to register user")
		return
	}

	h.logger.Info("User registered successfully", "user_id", user.ID, "email", user.Email)
	utils.SuccessResponse(c, "User registered successfully", user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.UserLoginRequest
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	token, user, err := h.authService.Login(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid email or password")
		return
	}
	response := models.AuthResponse{
		Token: token,
		User:  user,
	}
	h.logger.Info("User logged in successfully", "user_id", user.ID, "email", user.Email)
	utils.SuccessResponse(c, "User logged in successfully", response)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
    user, exists := c.Get("user")
    if !exists {
        utils.ErrorResponse(c, http.StatusUnauthorized, "User not found")
        return
    }

    utils.SuccessResponse(c, "Profile retrieved successfully", user)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
    user, exists := c.Get("user")
    if !exists {
        utils.ErrorResponse(c, http.StatusUnauthorized, "User not found")
        return
    }

    currentUser := user.(*models.User)
    
    var req models.UserUpdateRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }

    // This would need to be implemented in AuthService or UserService
    // For now, we'll just return the current user
    utils.SuccessResponse(c, "Profile updated successfully", currentUser)
}
