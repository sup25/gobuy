package controller

import (
	"context"
	"fmt"

	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	service "github.com/sup25/gobuy/internal/order/service"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateOrderController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		// fix: use c.Get instead of c.GetString
		userIDRaw, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userID, ok := userIDRaw.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user ID"})
			return
		}

		customerOID, err := primitive.ObjectIDFromHex(userID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user ID format"})
			return
		}

		var req service.CreateOrderRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		orders, clientSecret, err := service.CreateOrderService(ctx, req, client, userID, customerOID)
		if err != nil {
			fmt.Println("CreateOrderService error:", err)
			utils.RespondWithError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"message":       "order placed successfully",
			"orders":        orders,
			"client_secret": clientSecret,
			"expires_at":    orders[0].ExpiresAt.Unix(),
		})
	}
}
