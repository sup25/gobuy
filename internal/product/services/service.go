package services

import (
	"context"
	"log"
	"mime/multipart"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/sup25/gobuy/config/db"
	categoryModel "github.com/sup25/gobuy/internal/product/category/model"
	productModel "github.com/sup25/gobuy/internal/product/model"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func AddProductService(
	ctx context.Context,
	req productModel.CreateProductRequest,
	userID string,
	userName string,
	userEmail string,
	userRole string,
	client *mongo.Client,
	merchantID primitive.ObjectID,
	cld *cloudinary.Cloudinary, // You can even remove this parameter later if no longer used here!
) (productModel.ProductResponse, error) {

	categoryID, err := primitive.ObjectIDFromHex(req.CategoryID)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("invalid category ID", 400)
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("invalid user ID", 400)
	}

	// Fetch the full category to embed it
	categoryCollection := db.OpenCollection("categories", client)
	var category categoryModel.Category
	err = categoryCollection.FindOne(ctx, bson.M{"_id": categoryID}).Decode(&category)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return productModel.ProductResponse{}, utils.NewAppError("category not found", 404)
		}
		return productModel.ProductResponse{}, utils.NewAppError("failed to fetch category", 500)
	}

	// Map your structured user model
	createdByUser := productModel.ToProductUser(userObjectID, userName, userEmail, userRole)

	// Save everything in ONE single step
	product := productModel.Product{
		ID:          primitive.NewObjectID(),
		Name:        req.Name,
		Description: req.Description,
		Images:      req.Images, // 👈 Directly save the pre-uploaded Cloudinary URLs from React!
		Price:       req.Price,
		Stock:       req.Stock,
		Slug:        utils.Slugify(req.Name),
		Status:      req.Status,
		CategoryID:  categoryID,
		MerchantID:  merchantID,
		Category:    productModel.ToCategoryEmbed(&category),
		CreatedBy:   createdByUser,
		UpdatedBy:   createdByUser,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	productCollection := db.OpenCollection("products", client)
	res, err := productCollection.InsertOne(ctx, product)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("failed to add product", 500)
	}

	product.ID = res.InsertedID.(primitive.ObjectID)

	return product.ToResponse(), nil
}

// cleanupCloudinaryImages deletes uploaded images on rollback
func cleanupCloudinaryImages(ctx context.Context, cld *cloudinary.Cloudinary, publicIDs []string) {
	for _, id := range publicIDs {
		_, _ = cld.Upload.Destroy(ctx, uploader.DestroyParams{PublicID: id})
	}
}

func GetProductByIDService(
	ctx context.Context,
	productID string,
	client *mongo.Client,
) (productModel.ProductResponse, error) {
	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)
	var product productModel.Product

	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&product)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return productModel.ProductResponse{}, utils.NewAppError("product not found", 404)
		}
		return productModel.ProductResponse{}, utils.NewAppError("failed to fetch product", 500)
	}

	return product.ToResponse(), nil
}

func GetAllProductsService(
	ctx context.Context,
	categorySlug string,
	status string,
	page string,
	limit string,
	client *mongo.Client,
	userID string,
) ([]productModel.ProductResponse, error) {
	productCollection := db.OpenCollection("products", client)

	filter := bson.M{}

	if categorySlug != "" {
		filter["category_slug"] = categorySlug
	}

	if status != "" {
		filter["status"] = status
	}

	log.Printf(
		"GetAllProductsService called with categorySlug=%q status=%q page=%q limit=%q filter=%+v",
		categorySlug,
		status,
		page,
		limit,
		filter,
	)

	pageInt := utils.ParseInt(page)
	limitInt := utils.ParseInt(limit)

	if pageInt <= 0 {
		pageInt = 1
	}
	if limitInt <= 0 {
		limitInt = 20
	}

	opts := options.Find().
		SetSort(bson.M{"created_at": -1}).
		SetSkip(int64((pageInt - 1) * limitInt)).
		SetLimit(int64(limitInt))

	cursor, err := productCollection.Find(ctx, filter, opts)
	if err != nil {
		return nil, utils.NewAppError("failed to fetch products", 500)
	}
	defer cursor.Close(ctx)

	bookmarkedSet := map[primitive.ObjectID]bool{}
	if userID != "" {
		userObjID, err := primitive.ObjectIDFromHex(userID)
		if err == nil {
			userCollection := db.OpenCollection("users", client)
			var user struct {
				Bookmarks []primitive.ObjectID `bson:"bookmarks"`
			}
			err = userCollection.FindOne(ctx, bson.M{"_id": userObjID}).Decode(&user)
			if err == nil {
				for _, id := range user.Bookmarks {
					bookmarkedSet[id] = true
				}
			}
		}
	}

	var products []productModel.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, utils.NewAppError("failed to decode products", 500)
	}

	var response []productModel.ProductResponse
	for _, product := range products {
		r := product.ToResponse()
		r.IsBookmarked = bookmarkedSet[product.ID]
		response = append(response, r)
	}

	return response, nil
}

func UpdateProductService(
	ctx context.Context,
	productID string,
	req productModel.UpdateProductRequest,
	userID string,
	userName string,
	userEmail string,
	userRole string,
	client *mongo.Client,
	merchantID primitive.ObjectID,
	cld *cloudinary.Cloudinary,
	fileHeaders []*multipart.FileHeader,
) (productModel.ProductResponse, error) {

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("invalid user ID", 400)
	}

	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)

	// Check if product exists
	var existingProduct productModel.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&existingProduct)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return productModel.ProductResponse{}, utils.NewAppError("product not found", 404)
		}
		return productModel.ProductResponse{}, utils.NewAppError("failed to fetch product", 500)
	}

	updatedByUser := productModel.ToProductUser(userObjectID, userName, userEmail, userRole)

	update := bson.M{
		"updated_at": time.Now(),
		"updated_by": updatedByUser,
	}

	if req.Name != nil {
		update["name"] = *req.Name
	}
	if req.Slug != nil {
		update["slug"] = utils.Slugify(*req.Slug)
	}

	if req.Description != nil {
		update["description"] = *req.Description
	}
	if req.Price != nil {
		update["price"] = *req.Price
	}
	if req.Stock != nil {
		update["stock"] = *req.Stock
	}
	if req.Status != nil {
		update["status"] = *req.Status
	}
	if req.CategoryID != nil {
		categoryID, err := primitive.ObjectIDFromHex(*req.CategoryID)
		if err != nil {
			return productModel.ProductResponse{}, utils.NewAppError("invalid category ID", 400)
		}

		// Fetch full category to embed it
		categoryCollection := db.OpenCollection("categories", client)
		var category categoryModel.Category
		err = categoryCollection.FindOne(ctx, bson.M{"_id": categoryID}).Decode(&category)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return productModel.ProductResponse{}, utils.NewAppError("category not found", 404)
			}
			return productModel.ProductResponse{}, utils.NewAppError("failed to fetch category", 500)
		}

		update["category_id"] = categoryID
		update["category"] = productModel.ToCategoryEmbed(&category)
	}

	// Handle image uploads if new images provided
	if len(fileHeaders) > 0 {
		var imageURLs []string
		var uploadedPublicIDs []string

		for _, fileHeader := range fileHeaders {
			src, err := fileHeader.Open()
			if err != nil {
				cleanupCloudinaryImages(ctx, cld, uploadedPublicIDs)
				return productModel.ProductResponse{}, utils.NewAppError("failed to open image", 500)
			}
			defer src.Close()

			uploadResult, err := cld.Upload.Upload(ctx, src, uploader.UploadParams{
				Folder:       "products",
				ResourceType: "image",
			})
			if err != nil {
				cleanupCloudinaryImages(ctx, cld, uploadedPublicIDs)
				return productModel.ProductResponse{}, utils.NewAppError("failed to upload image", 500)
			}

			imageURLs = append(imageURLs, uploadResult.SecureURL)
			uploadedPublicIDs = append(uploadedPublicIDs, uploadResult.PublicID)
		}

		update["images"] = imageURLs
	}

	_, err = productCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": update},
	)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("failed to update product", 500)
	}

	// Fetch updated product
	var updatedProduct productModel.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedProduct)
	if err != nil {
		return productModel.ProductResponse{}, utils.NewAppError("failed to fetch updated product", 500)
	}

	return updatedProduct.ToResponse(), nil
}

func DeleteProductService(
	ctx context.Context,
	productID string,
	userRole string,
	client *mongo.Client,
) error {
	if userRole != "admin" && userRole != "manager" {
		return utils.NewAppError("unauthorized: only admin or manager can delete products", 403)
	}

	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)

	result, err := productCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return utils.NewAppError("failed to delete product", 500)
	}

	if result.DeletedCount == 0 {
		return utils.NewAppError("product not found", 404)
	}

	return nil
}

func AddToBookmarkService(
	ctx context.Context,
	productID string,
	userID string,
	client *mongo.Client,
) error {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewAppError("invalid user ID", 400)
	}

	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)

	// Check if product exists
	var existingProduct productModel.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&existingProduct)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return utils.NewAppError("product not found", 404)
		}
		return utils.NewAppError("failed to fetch product", 500)
	}

	// Add product to user's bookmarks
	userCollection := db.OpenCollection("users", client)
	_, err = userCollection.UpdateOne(
		ctx,
		bson.M{"_id": userObjectID},
		bson.M{"$addToSet": bson.M{"bookmarks": objID}},
	)
	if err != nil {
		return utils.NewAppError("failed to add product to bookmarks", 500)
	}

	return nil
}

func RemoveFromBookmarkService(
	ctx context.Context,
	productID string,
	userID string,
	client *mongo.Client,
) error {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewAppError("invalid user ID", 400)
	}

	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)

	// Check if product exists
	var existingProduct productModel.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&existingProduct)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return utils.NewAppError("product not found", 404)
		}
		return utils.NewAppError("failed to fetch product", 500)
	}

	// Remove product from user's bookmarks
	userCollection := db.OpenCollection("users", client)
	_, err = userCollection.UpdateOne(
		ctx,
		bson.M{"_id": userObjectID},
		bson.M{"$pull": bson.M{"bookmarks": objID}},
	)
	if err != nil {
		return utils.NewAppError("failed to remove product from bookmarks", 500)
	}

	return nil
}

func GetBookmarkedProductsService(
	ctx context.Context,
	userID string,
	client *mongo.Client,
) ([]productModel.ProductResponse, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, utils.NewAppError("invalid user ID", 400)
	}

	userCollection := db.OpenCollection("users", client)
	var user struct {
		Bookmarks []primitive.ObjectID `bson:"bookmarks"`
	}
	err = userCollection.FindOne(ctx, bson.M{"_id": userObjID}).Decode(&user)
	if err != nil {
		return nil, utils.NewAppError("user not found", 404)
	}

	if len(user.Bookmarks) == 0 {
		return []productModel.ProductResponse{}, nil
	}

	productCollection := db.OpenCollection("products", client)
	cursor, err := productCollection.Find(ctx, bson.M{
		"_id": bson.M{"$in": user.Bookmarks},
	})
	if err != nil {
		return nil, utils.NewAppError("failed to fetch bookmarks", 500)
	}
	defer cursor.Close(ctx)

	var products []productModel.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, utils.NewAppError("failed to decode products", 500)
	}

	var response []productModel.ProductResponse
	for _, product := range products {
		r := product.ToResponse()
		r.IsBookmarked = true // all of these are bookmarked by definition
		response = append(response, r)
	}

	return response, nil
}

func AddToCartService(
	ctx context.Context,
	productID string,
	userID string,
	client *mongo.Client,
) error {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewAppError("invalid user ID", 400)
	}

	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)

	// Check if product exists
	var existingProduct productModel.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&existingProduct)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return utils.NewAppError("product not found", 404)
		}
		return utils.NewAppError("failed to fetch product", 500)
	}

	// Add product to user's cart
	userCollection := db.OpenCollection("users", client)
	_, err = userCollection.UpdateOne(
		ctx,
		bson.M{"_id": userObjectID},
		bson.M{"$addToSet": bson.M{"cart": objID}},
	)
	if err != nil {
		return utils.NewAppError("failed to add product to cart", 500)
	}

	return nil
}

func RemoveFromCartService(
	ctx context.Context,
	productID string,
	userID string,
	client *mongo.Client,
) error {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return utils.NewAppError("invalid user ID", 400)
	}

	objID, err := primitive.ObjectIDFromHex(productID)
	if err != nil {
		return utils.NewAppError("invalid product ID", 400)
	}

	productCollection := db.OpenCollection("products", client)

	// Check if product exists
	var existingProduct productModel.Product
	err = productCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&existingProduct)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return utils.NewAppError("product not found", 404)
		}
		return utils.NewAppError("failed to fetch product", 500)
	}

	// Remove product from user's cart
	userCollection := db.OpenCollection("users", client)
	_, err = userCollection.UpdateOne(
		ctx,
		bson.M{"_id": userObjectID},
		bson.M{"$pull": bson.M{"cart": objID}},
	)
	if err != nil {
		return utils.NewAppError("failed to remove product from cart", 500)
	}

	return nil
}

func GetCartProductsService(
	ctx context.Context,
	userID string,
	client *mongo.Client,
) ([]productModel.ProductResponse, error) {
	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, utils.NewAppError("invalid user ID", 400)
	}

	userCollection := db.OpenCollection("users", client)
	var user struct {
		Cart []primitive.ObjectID `bson:"cart"`
	}
	err = userCollection.FindOne(ctx, bson.M{"_id": userObjID}).Decode(&user)
	if err != nil {
		return nil, utils.NewAppError("user not found", 404)
	}

	if len(user.Cart) == 0 {
		return []productModel.ProductResponse{}, nil
	}

	productCollection := db.OpenCollection("products", client)
	cursor, err := productCollection.Find(ctx, bson.M{
		"_id": bson.M{"$in": user.Cart},
	})
	if err != nil {
		return nil, utils.NewAppError("failed to fetch cart", 500)
	}
	defer cursor.Close(ctx)

	var products []productModel.Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, utils.NewAppError("failed to decode products", 500)
	}

	var response []productModel.ProductResponse
	for _, product := range products {
		r := product.ToResponse()
		r.IsCart = true
		response = append(response, r)
	}

	return response, nil
}
