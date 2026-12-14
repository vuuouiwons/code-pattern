package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"clean-code/internal/adapter/http/dto"
	"clean-code/internal/adapter/http/response"
	"clean-code/internal/domain"
)

// AuthHandler handles HTTP authentication requests by delegating to domain.UserUseCase.
type AuthHandler struct {
	userUseCase domain.UserUseCase
}

// NewAuthHandler constructs a new AuthHandler.
func NewAuthHandler(userUseCase domain.UserUseCase) *AuthHandler {
	return &AuthHandler{userUseCase: userUseCase}
}

// Register handles POST /api/v1/auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	user, err := h.userUseCase.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.ToUserResponse(user))
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	token, user, err := h.userUseCase.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.LoginResponse{
		Token: token,
		User:  dto.ToUserResponse(user),
	})
}
