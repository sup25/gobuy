package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sup25/gobuy/pkg/utils"
)

// AuthMiddleware validates JWT token from cookie and sets user info in context
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get token from cookie
		token, err := c.Cookie("access_token")
		if err != nil {
			utils.RespondWithError(c, utils.NewAppError("Unauthorized - No token provided", http.StatusUnauthorized))
			c.Abort()
			return
		}

		// Validate and parse token
		secretKey := []byte(os.Getenv("SECRET_KEY"))
		parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
			// Verify signing method
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return secretKey, nil
		})

		if err != nil || !parsedToken.Valid {
			utils.RespondWithError(c, utils.NewAppError("Unauthorized - Invalid token", http.StatusUnauthorized))
			c.Abort()
			return
		}

		// Extract claims
		claims, ok := parsedToken.Claims.(jwt.MapClaims)
		if !ok {
			utils.RespondWithError(c, utils.NewAppError("Unauthorized - Invalid token claims", http.StatusUnauthorized))
			c.Abort()
			return
		}

		// Set user info in context for use in handlers
		c.Set("user_id", claims["sub"])
		c.Set("email", claims["email"])
		c.Set("name", claims["name"])
		c.Set("role", claims["role"])
		c.Set("merchant_id", claims["merchant_id"])

		c.Next()
	}
}
