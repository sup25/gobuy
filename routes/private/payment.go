package private

import (
	"github.com/gin-gonic/gin"
	paymentController "github.com/sup25/gobuy/internal/payment/controller"
	"github.com/sup25/gobuy/internal/permissions"
	"github.com/sup25/gobuy/pkg/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupPaymentRoutes(rg *gin.RouterGroup, client *mongo.Client) {
	paymentRoutes := rg.Group("/payment")
	{
		paymentRoutes.POST("/create-intent", middleware.RequirePermission(permissions.PaymentProcess), paymentController.CreatePaymentIntentController(client))
	}
}
