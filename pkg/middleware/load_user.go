package middleware

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sup25/gobuy/config/db"
	"github.com/sup25/gobuy/internal/user/models"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// LoadCurrentUser loads the authenticated user from MongoDB (using the user_id
// set by AuthMiddleware) and stores it in the context under "user" so that the
// permission middlewares can use it. It must run after AuthMiddleware.
func LoadCurrentUser(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDHex := c.GetString("user_id")
		userID, err := primitive.ObjectIDFromHex(userIDHex)
		if err != nil {
			utils.RespondWithError(c, utils.NewAppError("unauthorized", http.StatusUnauthorized))
			c.Abort()
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()

		var user models.User
		err = db.OpenCollection("users", client).FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				utils.RespondWithError(c, utils.NewAppError("unauthorized", http.StatusUnauthorized))
			} else {
				utils.RespondWithError(c, utils.NewAppError("failed to load user", http.StatusInternalServerError))
			}
			c.Abort()
			return
		}

		c.Set("user", &user)
		c.Set("role", string(user.Role))
		if user.MerchantID != nil {
			c.Set("merchant_id", user.MerchantID.Hex())
		}

		c.Next()
	}
}
