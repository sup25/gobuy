package utils

import (
	"github.com/gin-gonic/gin"
)

// AppError represents application errors
type AppError struct {
	Message string
	Code    int
	Details interface{}
}

// Error implements the error interface
func (e *AppError) Error() string {
	return e.Message
}

// NewAppError creates a simple error
func NewAppError(message string, code int) *AppError {
	return &AppError{
		Message: message,
		Code:    code,
		Details: nil,
	}
}

// NewAppErrorWithDetails creates an error with additional details
func NewAppErrorWithDetails(message string, code int, details interface{}) *AppError {
	return &AppError{
		Message: message,
		Code:    code,
		Details: details,
	}
}

// RespondWithError handles all error responses
func RespondWithError(c *gin.Context, err error) {
	if appErr, ok := err.(*AppError); ok {
		response := gin.H{
			"error": appErr.Message,
		}
		if appErr.Details != nil {
			response["details"] = appErr.Details
		}
		c.JSON(appErr.Code, response)
	} else {
		// Fallback for unexpected errors
		c.JSON(500, gin.H{
			"error": "Internal server error",
		})
	}
}

// SendSuccess handles all success responses
func SendSuccess(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}
