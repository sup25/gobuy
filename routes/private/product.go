package private

import (
	"github.com/gin-gonic/gin"
	"github.com/sup25/gobuy/config/cloudinary"
	productController "github.com/sup25/gobuy/internal/product/controllers"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupProductRoutes(rg *gin.RouterGroup, client *mongo.Client) {
	cld := cloudinary.InitCloudinary()
	productRoutes := rg.Group("/products")
	{
		productRoutes.GET("/sign-upload", productController.GetUploadSignatureController(cld))
		productRoutes.POST("", productController.AddProductController(client, cld))
		productRoutes.PATCH("/:id", productController.UpdateProductController(client, cld))
		productRoutes.GET("", productController.GetAllProductsController(client))
		productRoutes.GET("/:id", productController.GetProductByIDController(client))
		productRoutes.DELETE("/:id", productController.DeleteProductController(client))
		productRoutes.POST("/:id/bookmark", productController.AddToBookmarkController(client))
		productRoutes.DELETE("/:id/bookmark", productController.RemoveFromBookmarkController(client))
		productRoutes.GET("/bookmarks", productController.GetBookmarkedProductsController(client))
		productRoutes.POST("/:id/cart", productController.AddToCartController(client))
		productRoutes.DELETE("/:id/cart", productController.RemoveFromCartController(client))
		productRoutes.GET("/cart", productController.GetCartProductsController(client))
	}

}
