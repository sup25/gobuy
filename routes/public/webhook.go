package public

import (
	"github.com/gin-gonic/gin"
	stripeHandler "github.com/sup25/gobuy/internal/webhooks/stripe"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupWebhookRoutes(rg *gin.RouterGroup, client *mongo.Client) {
	webhookRoutes := rg.Group("/webhooks")
	{
		// Stripe calls this directly — no auth middleware, verified by Stripe signature instead
		webhookRoutes.POST("/stripe", stripeHandler.StripeWebhookHandler(client))
	}
}
