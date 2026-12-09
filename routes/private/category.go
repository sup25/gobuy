package private

import (
	"github.com/gin-gonic/gin"
	categoryController "github.com/sup25/gobuy/internal/product/category/controllers"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupCategoryRoutes(rg *gin.RouterGroup, client *mongo.Client) {
	categoryRoutes := rg.Group("/categories")
	{
		categoryRoutes.POST("", categoryController.AddProductCategoryController(client))
		categoryRoutes.GET("", categoryController.GetAllCategoriesController(client))
		categoryRoutes.PATCH("/:id", categoryController.UpdateCategoryController(client))
		categoryRoutes.DELETE("/:id", categoryController.DeleteCategoryController(client))
	}
}
