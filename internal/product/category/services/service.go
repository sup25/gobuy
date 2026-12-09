package services

import (
	"context"

	"github.com/sup25/gobuy/config/db"
	categoryModel "github.com/sup25/gobuy/internal/product/category/model"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func AddProductCategoryService(
	ctx context.Context,
	req categoryModel.CategoryRequest,
	client *mongo.Client,
) (categoryModel.CategoryResponse, error) {

	categoryCollection := db.OpenCollection("categories", client)

	slug := req.Slug
	if slug == "" {
		slug = utils.Slugify(req.Name)
	}

	count, err := categoryCollection.CountDocuments(ctx, bson.M{"slug": slug})
	if err != nil {
		return categoryModel.CategoryResponse{}, utils.NewAppError("database error", 500)
	}
	if count > 0 {
		return categoryModel.CategoryResponse{}, utils.NewAppError("category with this slug already exists", 409)
	}

	category := categoryModel.Category{
		ID:       primitive.NewObjectID(),
		Name:     req.Name,
		Slug:     slug,
		IsActive: req.IsActive,
	}

	res, err := categoryCollection.InsertOne(ctx, category)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return categoryModel.CategoryResponse{}, utils.NewAppError("category already exists", 409)
		}
		return categoryModel.CategoryResponse{}, utils.NewAppError("failed to add category", 500)
	}

	category.ID = res.InsertedID.(primitive.ObjectID)

	return category.ToResponse(), nil
}

func GetAllCategoriesService(
	ctx context.Context,
	client *mongo.Client,
) ([]categoryModel.CategoryResponse, error) {
	categoryCollection := db.OpenCollection("categories", client)
	cursor, err := categoryCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, utils.NewAppError("database error", 500)
	}
	defer cursor.Close(ctx)
	var categories []categoryModel.Category
	if err = cursor.All(ctx, &categories); err != nil {
		return nil, utils.NewAppError("failed to fetch categories", 500)
	}
	var res []categoryModel.CategoryResponse
	for _, category := range categories {
		res = append(res, category.ToResponse())
	}
	return res, nil
}

func UpdateCategoryService(
	ctx context.Context,
	categoryID string,
	req categoryModel.CategoryRequest,
	client *mongo.Client,
) (categoryModel.CategoryResponse, error) {
	categoryCollection := db.OpenCollection("categories", client)
	objID, err := primitive.ObjectIDFromHex(categoryID)
	if err != nil {
		return categoryModel.CategoryResponse{}, utils.NewAppError("invalid category ID", 400)
	}
	_, err = categoryCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"name": req.Name, "slug": req.Slug, "is_active": req.IsActive}})
	if err != nil {
		return categoryModel.CategoryResponse{}, utils.NewAppError("failed to update category", 500)
	}
	var category categoryModel.Category
	err = categoryCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&category)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return categoryModel.CategoryResponse{}, utils.NewAppError("category not found", 404)
		}
		return categoryModel.CategoryResponse{}, utils.NewAppError("failed to fetch category", 500)
	}
	return category.ToResponse(), nil
}

func DeleteCategoryService(
	ctx context.Context,
	categoryID string,
	client *mongo.Client,
) error {
	categoryCollection := db.OpenCollection("categories", client)
	objID, err := primitive.ObjectIDFromHex(categoryID)
	if err != nil {
		return utils.NewAppError("invalid category ID", 400)
	}
	_, err = categoryCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return utils.NewAppError("failed to delete category", 500)
	}
	return nil
}
