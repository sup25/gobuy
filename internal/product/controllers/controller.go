package controllers

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gin-gonic/gin"
	permissions "github.com/sup25/gobuy/internal/permissions"
	productModels "github.com/sup25/gobuy/internal/product/model"
	"github.com/sup25/gobuy/internal/product/services"

	// userModels "github.com/sup25/gobuy/internal/user/models"
	userService "github.com/sup25/gobuy/internal/user/service"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// AddProductController creates a new product
/* func AddProductController(client *mongo.Client, cld *cloudinary.Cloudinary) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		userName := c.GetString("name")
		userEmail := c.GetString("email")
		userRole := c.GetString("role")

		user, err := userService.GetUserFull(ctx, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}
		fmt.Printf("user.Role: %q | RoleManager constant: %q | match: %v\n",
			user.Role,
			userModels.RoleManager,
			user.Role == userModels.RoleManager,
		)
		checker := permissions.NewChecker()
		merchantScope := primitive.NilObjectID
		if user.MerchantID != nil {
			merchantScope = *user.MerchantID
		}

		hasPermission := checker.HasPermissionForResource(user, permissions.ProductCreate, merchantScope)
		if !hasPermission {
			utils.RespondWithError(c, utils.NewAppError(
				"unauthorized: "+userRole+" does not have permission to add products", 403,
			))
			return
		}

		fmt.Printf("UserID: %s, UserName: %s, UserEmail: %s, UserRole: %s\n",
			userID, userName, userEmail, userRole)

		//  Parse multipart form FIRST
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			utils.RespondWithError(c, utils.NewAppError("failed to parse form: "+err.Error(), 400))
			return
		}

		// ShouldBind instead of ShouldBindJSON
		var req productModels.CreateProductRequest
		if err := c.ShouldBind(&req); err != nil {
			utils.RespondWithError(c, utils.NewAppError(err.Error(), 400))
			return
		}

		// Now safe to access MultipartForm
		fileHeaders := c.Request.MultipartForm.File["images"]
		if len(fileHeaders) == 0 {
			utils.RespondWithError(c, utils.NewAppError("at least one image is required", 400))
			return
		}

		res, err := services.AddProductService(ctx, req, userID, userName, userEmail, userRole, client, merchantScope, cld, fileHeaders)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusCreated, "Product created successfully", res)
	}
} */
func AddProductController(client *mongo.Client, cld *cloudinary.Cloudinary) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		userName := c.GetString("name")
		userEmail := c.GetString("email")
		userRole := c.GetString("role")

		user, err := userService.GetUserFull(ctx, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		checker := permissions.NewChecker()
		merchantScope := primitive.NilObjectID
		if user.MerchantID != nil {
			merchantScope = *user.MerchantID
		}

		hasPermission := checker.HasPermissionForResource(user, permissions.ProductCreate, merchantScope)
		if !hasPermission {
			utils.RespondWithError(c, utils.NewAppError(
				"unauthorized: "+userRole+" does not have permission to add products", 403,
			))
			return
		}

		var req productModels.CreateProductRequest
		// Switch from ShouldBind to ShouldBindJSON to read standard application/json body
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.RespondWithError(c, utils.NewAppError("invalid request JSON: "+err.Error(), 400))
			return
		}

		// Note: Removed the fileHeaders parameter entirely from the function call!
		res, err := services.AddProductService(ctx, req, userID, userName, userEmail, userRole, client, merchantScope, cld)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusCreated, "Product created successfully", res)
	}
}

// GetProductByIDController retrieves a single product by ID
func GetProductByIDController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		productID := c.Param("id")

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		res, err := services.GetProductByIDService(ctx, productID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product retrieved successfully", res)
	}
}

// GetAllProductsController retrieves all products with optional filters
func GetAllProductsController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		categorySlug := c.Param("slug")
		status := c.Query("status")
		page := c.Query("page")
		limit := c.Query("limit")

		userID := ""
		if token, err := c.Cookie("access_token"); err == nil {
			if claims, err := utils.ParseJWT(token); err == nil {
				if sub, ok := claims["sub"].(string); ok {
					userID = sub
				}
			}
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		res, err := services.GetAllProductsService(ctx, categorySlug, status, page, limit, client, userID)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}
		for _, p := range res {
			log.Printf("Product: %-30s | IsBookmarked: %v", p.Name, p.IsBookmarked)
		}
		utils.SendSuccess(c, http.StatusOK, "Products retrieved successfully", res)
	}
}

// UpdateProductController updates an existing product
func UpdateProductController(client *mongo.Client, cld *cloudinary.Cloudinary) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		userName := c.GetString("name")
		userEmail := c.GetString("email")
		userRole := c.GetString("role")
		productID := c.Param("id")

		user, err := userService.GetUserFull(ctx, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		checker := permissions.NewChecker()
		merchantScope := primitive.NilObjectID
		if user.MerchantID != nil {
			merchantScope = *user.MerchantID
		}

		hasPermission := checker.HasPermissionForResource(user, permissions.ProductUpdate, merchantScope)
		if !hasPermission {
			utils.RespondWithError(c, utils.NewAppError(
				"unauthorized: "+userRole+" does not have permission to update products", 403,
			))
			return
		}

		// Parse multipart form first
		if err := c.Request.ParseMultipartForm(10 << 20); err != nil {
			utils.RespondWithError(c, utils.NewAppError("failed to parse form: "+err.Error(), 400))
			return
		}

		var req productModels.UpdateProductRequest
		if err := c.ShouldBind(&req); err != nil {
			utils.RespondWithError(c, utils.NewAppError(err.Error(), 400))
			return
		}

		// Images are optional on update
		var fileHeaders []*multipart.FileHeader
		if c.Request.MultipartForm != nil {
			fileHeaders = c.Request.MultipartForm.File["images"]
			// If the "images" key was explicitly submitted but empty, reject it
			if _, exists := c.Request.MultipartForm.File["images"]; exists && len(fileHeaders) == 0 {
				utils.RespondWithError(c, utils.NewAppError("images field provided but no files attached", 400))
				return
			}
		}

		res, err := services.UpdateProductService(ctx, productID, req, userID, userName, userEmail, userRole, client, merchantScope, cld, fileHeaders)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product updated successfully", res)
	}
}

// DeleteProductController deletes a product
func DeleteProductController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := c.GetString("role")
		productID := c.Param("id")

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		err := services.DeleteProductService(ctx, productID, userRole, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product deleted successfully", nil)
	}
}

// Add to bookmarks
func AddToBookmarkController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		productID := c.Param("id")

		err := services.AddToBookmarkService(ctx, productID, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product added to bookmarks successfully", nil)
	}
}

// Remove from bookmarks
func RemoveFromBookmarkController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		productID := c.Param("id")

		err := services.RemoveFromBookmarkService(ctx, productID, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product removed from bookmarks successfully", nil)
	}
}

// Get bookmarked products
func GetBookmarkedProductsController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")

		res, err := services.GetBookmarkedProductsService(ctx, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Bookmarked products retrieved successfully", res)
	}
}

// Add to cart
func AddToCartController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		productID := c.Param("id")

		err := services.AddToCartService(ctx, productID, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product added to cart successfully", nil)
	}
}

// Get cart products
func GetCartProductsController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")

		res, err := services.GetCartProductsService(ctx, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Cart products retrieved successfully", res)
	}
}

// Remove from cart
func RemoveFromCartController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID := c.GetString("user_id")
		productID := c.Param("id")

		err := services.RemoveFromCartService(ctx, productID, userID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Product removed from cart successfully", nil)
	}
}

func GetUploadSignatureController(cld *cloudinary.Cloudinary) gin.HandlerFunc {
	return func(c *gin.Context) {

		rawURL := os.Getenv("CLOUDINARY_URL")
		parsedURL, err := url.Parse(rawURL)
		if err != nil || parsedURL.User == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid or missing CLOUDINARY_URL environment variable"})
			return
		}

		cloudName := parsedURL.Host
		apiKey := parsedURL.User.Username()
		apiSecret, _ := parsedURL.User.Password()

		timestamp := time.Now().Unix()

		stringToSign := fmt.Sprintf("timestamp=%d%s", timestamp, apiSecret)

		hash := sha1.New()
		hash.Write([]byte(stringToSign))
		signature := hex.EncodeToString(hash.Sum(nil))

		c.JSON(http.StatusOK, gin.H{
			"signature":  signature,
			"timestamp":  timestamp,
			"api_key":    apiKey,
			"cloud_name": cloudName,
		})
	}
}
