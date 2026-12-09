package private

import (
	"github.com/gin-gonic/gin"
	controller "github.com/sup25/gobuy/internal/order/controller"
	"github.com/sup25/gobuy/internal/permissions"
	"github.com/sup25/gobuy/pkg/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupOrderRoutes(r *gin.RouterGroup, client *mongo.Client) {
	r.POST("/orders", middleware.RequirePermission(permissions.OrderCreate), controller.CreateOrderController(client))

}
