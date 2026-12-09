package middleware

import (
	"net/http"

	"github.com/sup25/gobuy/internal/permissions"
	"github.com/sup25/gobuy/internal/user/models"
	"github.com/sup25/gobuy/pkg/utils"

	"github.com/gin-gonic/gin"
)

var checker = permissions.NewChecker()

// currentUser returns the authenticated user stored by LoadCurrentUser.
// If it is missing or of the wrong type it responds 401, aborts and returns false.
func currentUser(c *gin.Context) (*models.User, bool) {
	value, exists := c.Get("user")
	if exists {
		if userModel, ok := value.(*models.User); ok && userModel != nil {
			return userModel, true
		}
	}
	utils.RespondWithError(c, utils.NewAppError("unauthorized", http.StatusUnauthorized))
	c.Abort()
	return nil, false
}

// RequirePermission middleware checks if user has required permission
func RequirePermission(permission permissions.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		userModel, ok := currentUser(c)
		if !ok {
			return
		}

		if !checker.HasPermission(userModel, permission) {
			utils.RespondWithError(c, utils.NewAppError("insufficient permissions", http.StatusForbidden))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission checks if user has any of the specified permissions
func RequireAnyPermission(permissions ...permissions.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		userModel, ok := currentUser(c)
		if !ok {
			return
		}

		if !checker.HasAnyPermission(userModel, permissions...) {
			utils.RespondWithError(c, utils.NewAppError("insufficient permissions", http.StatusForbidden))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAllPermissions checks if user has all of the specified permissions
func RequireAllPermissions(permissions ...permissions.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		userModel, ok := currentUser(c)
		if !ok {
			return
		}

		if !checker.HasAllPermissions(userModel, permissions...) {
			utils.RespondWithError(c, utils.NewAppError("insufficient permissions", http.StatusForbidden))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole middleware checks if user has required role
func RequireRole(roles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userModel, ok := currentUser(c)
		if !ok {
			return
		}

		hasRole := false
		for _, role := range roles {
			if userModel.Role == role {
				hasRole = true
				break
			}
		}

		if !hasRole {
			utils.RespondWithError(c, utils.NewAppError("insufficient role", http.StatusForbidden))
			c.Abort()
			return
		}

		c.Next()
	}
}
