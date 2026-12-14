package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"service-repository-controller/internal/dto"
	"service-repository-controller/internal/service"
	"service-repository-controller/pkg/response"
)

// AuthController handles HTTP requests for user authentication.
type AuthController interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
}

type authController struct {
	authService service.AuthService
}

// NewAuthController creates an AuthController backed by an AuthService.
func NewAuthController(authService service.AuthService) AuthController {
	return &authController{authService: authService}
}

func (ctrl *authController) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid registration payload", formatValidationErrors(err))
		return
	}

	user, err := ctrl.authService.Register(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrEmailAlreadyExists) {
			response.Error(c, http.StatusConflict, "EMAIL_CONFLICT", "An account with this email already exists", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to register user", nil)
		return
	}

	response.Success(c, http.StatusCreated, "User registered successfully", user)
}

func (ctrl *authController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid login payload", formatValidationErrors(err))
		return
	}

	res, err := ctrl.authService.Login(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			response.Error(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to authenticate user", nil)
		return
	}

	response.Success(c, http.StatusOK, "Login successful", res)
}
