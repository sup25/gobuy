package private

import (
	"github.com/gin-gonic/gin"
	merchantController "github.com/sup25/gobuy/internal/merchant/controllers"
	"github.com/sup25/gobuy/internal/permissions"
	"github.com/sup25/gobuy/pkg/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupMerchantRoutes(rg *gin.RouterGroup, client *mongo.Client) {
	merchantRoutes := rg.Group("/merchant", middleware.RequirePermission(permissions.MerchantOnboard))
	{
		merchantRoutes.POST("/connect", merchantController.CreateConnectAccountController(client))
		merchantRoutes.POST("/onboard", merchantController.CreateAccountLinkController(client))
		merchantRoutes.GET("/status", merchantController.CheckOnboardingStatusController(client))
	}
}
