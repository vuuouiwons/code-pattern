package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"clean-code/internal/domain"
)

// APIResponse is the standardized JSON envelope for all HTTP responses.
type APIResponse struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

// ErrorBody carries structured error details in HTTP error responses.
type ErrorBody struct {
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Success writes a standardized JSON success response.
func Success(c *gin.Context, statusCode int, data any) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Data:    data,
	})
}

// Error writes a standardized JSON error response.
func Error(c *gin.Context, statusCode int, message string, details any) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error: &ErrorBody{
			Message: message,
			Details: details,
		},
	})
}

// AbortError writes a standardized JSON error response and aborts the Gin middleware chain.
func AbortError(c *gin.Context, statusCode int, message string) {
	c.AbortWithStatusJSON(statusCode, APIResponse{
		Success: false,
		Error: &ErrorBody{
			Message: message,
		},
	})
}

// ValidationError formats Gin/validator binding errors into a 400 Bad Request response.
func ValidationError(c *gin.Context, err error) {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		fieldErrors := make([]map[string]string, 0, len(validationErrs))
		for _, fe := range validationErrs {
			fieldErrors = append(fieldErrors, map[string]string{
				"field": fe.Namespace(),
				"rule":  fe.Tag(),
				"param": fe.Param(),
			})
		}
		Error(c, http.StatusBadRequest, "validation failed", fieldErrors)
		return
	}

	Error(c, http.StatusBadRequest, "invalid request payload", err.Error())
}

// MapDomainError centrally maps domain sentinel errors to HTTP status codes and client-safe messages.
func MapDomainError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound, domain.ErrNotFound.Error()
	case errors.Is(err, domain.ErrDuplicateEmail):
		return http.StatusConflict, domain.ErrDuplicateEmail.Error()
	case errors.Is(err, domain.ErrInvalidCredentials):
		return http.StatusUnauthorized, domain.ErrInvalidCredentials.Error()
	case errors.Is(err, domain.ErrInvalidToken):
		return http.StatusUnauthorized, domain.ErrInvalidToken.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusBadRequest, err.Error()
	default:
		return http.StatusInternalServerError, "internal server error"
	}
}

// HandleError translates a domain error into its corresponding HTTP response.
func HandleError(c *gin.Context, err error) {
	statusCode, message := MapDomainError(err)
	Error(c, statusCode, message, nil)
}
