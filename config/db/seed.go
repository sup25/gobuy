package db

import (
	"context"
	"fmt"
	"time"

	"github.com/sup25/gobuy/internal/permissions"
	"github.com/sup25/gobuy/internal/user/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func SeedAdminAndManager(client *mongo.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userCollection := client.Database(dbName).Collection("users")
	merchantCollection := client.Database(dbName).Collection("merchants")

	demoMerchantID := primitive.NewObjectID()

	// ─── Permissions ──────────────────────────────────────────────────────────

	systemAdminPermissions := []string{
		permissions.PlatformManageMerchants.String(),
		permissions.PlatformViewAnalytics.String(),
		permissions.PlatformManageUsers.String(),
		permissions.PlatformManageRoles.String(),
		permissions.PermissionManage.String(),
	}

	merchantAdminPermissions := []string{
		permissions.ProductCreate.String(),
		permissions.ProductRead.String(),
		permissions.ProductUpdate.String(),
		permissions.ProductDelete.String(),
		permissions.ProductList.String(),
		permissions.OrderCreate.String(),
		permissions.OrderRead.String(),
		permissions.OrderUpdate.String(),
		permissions.OrderDelete.String(),
		permissions.OrderList.String(),
		permissions.InventoryCreate.String(),
		permissions.InventoryRead.String(),
		permissions.InventoryUpdate.String(),
		permissions.InventoryDelete.String(),
		permissions.UserCreate.String(),
		permissions.UserRead.String(),
		permissions.UserUpdate.String(),
		permissions.UserDelete.String(),
		permissions.UserList.String(),
		permissions.PaymentProcess.String(),
		permissions.PaymentRefund.String(),
		permissions.PaymentView.String(),
	}

	managerPermissions := []string{
		permissions.ProductCreate.String(),
		permissions.ProductRead.String(),
		permissions.ProductUpdate.String(),
		permissions.ProductDelete.String(),
		permissions.ProductList.String(),
		permissions.OrderCreate.String(),
		permissions.OrderRead.String(),
		permissions.OrderUpdate.String(),
		permissions.OrderDelete.String(),
		permissions.OrderList.String(),
		permissions.InventoryCreate.String(),
		permissions.InventoryRead.String(),
		permissions.InventoryUpdate.String(),
		permissions.InventoryDelete.String(),
		permissions.UserRead.String(),
		permissions.UserList.String(),
		permissions.PaymentProcess.String(),
		permissions.PaymentView.String(),
	}

	// ─── Seed merchant document ───────────────────────────────────────────────

	merchantCount, err := merchantCollection.CountDocuments(ctx, bson.M{"_id": demoMerchantID})
	if err != nil {
		return fmt.Errorf("failed to check existing merchants: %v", err)
	}

	if merchantCount == 0 {
		merchantDoc := bson.M{
			"_id":               demoMerchantID,
			"name":              "Demo Merchant Shop",
			"email":             "merchant@example.com",
			"owner_id":          primitive.NilObjectID, // updated after user inserted
			"stripe_account_id": "",
			"status":            "pending",
			"charges_enabled":   false,
			"payouts_enabled":   false,
			"created_at":        time.Now(),
			"updated_at":        time.Now(),
		}
		_, err = merchantCollection.InsertOne(ctx, merchantDoc)
		if err != nil {
			return fmt.Errorf("failed to insert merchant: %v", err)
		}
		fmt.Println("Demo merchant document seeded")
	} else {
		fmt.Println("Demo merchant already exists, skipping")
	}

	// ─── Users to seed ────────────────────────────────────────────────────────

	usersToSeed := []struct {
		User        models.User
		Password    string
		Permissions []string
	}{
		{
			User: models.User{
				Name:       "System Admin",
				Email:      "admin@gobuy.com",
				Role:       models.RoleSystemAdmin,
				MerchantID: nil,
			},
			Password:    "@Hala_madrid123",
			Permissions: systemAdminPermissions,
		},
		{
			User: models.User{
				Name:       "Demo Merchant",
				Email:      "merchant@example.com",
				Role:       models.RoleMerchantAdmin,
				MerchantID: &demoMerchantID,
			},
			Password:    "@Hala_madrid123",
			Permissions: merchantAdminPermissions,
		},
		{
			User: models.User{
				Name:       "Demo Manager",
				Email:      "manager@example.com",
				Role:       models.RoleManager,
				MerchantID: &demoMerchantID,
			},
			Password:    "@Hala_madrid123",
			Permissions: managerPermissions,
		},
	}

	// ─── Insert users ─────────────────────────────────────────────────────────

	for _, seedData := range usersToSeed {
		count, err := userCollection.CountDocuments(ctx, bson.M{"email": seedData.User.Email})
		if err != nil {
			return fmt.Errorf("failed to check existing users: %v", err)
		}

		if count > 0 {
			fmt.Printf("%s already exists, skipping\n", seedData.User.Email)
			continue
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(seedData.Password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash password: %v", err)
		}

		seedData.User.Password = string(hashedPassword)
		seedData.User.CreatedAt = time.Now()
		seedData.User.UpdatedAt = time.Now()
		seedData.User.IsEmailVerified = true
		seedData.User.Permissions = seedData.Permissions

		result, err := userCollection.InsertOne(ctx, seedData.User)
		if err != nil {
			return fmt.Errorf("failed to insert %s: %v", seedData.User.Email, err)
		}

		insertedUserID := result.InsertedID.(primitive.ObjectID)

		// update merchant owner_id once merchant_admin is inserted
		if seedData.User.Role == models.RoleMerchantAdmin {
			_, err = merchantCollection.UpdateOne(
				ctx,
				bson.M{"_id": demoMerchantID},
				bson.M{"$set": bson.M{
					"owner_id":   insertedUserID,
					"updated_at": time.Now(),
				}},
			)
			if err != nil {
				return fmt.Errorf("failed to update merchant owner_id: %v", err)
			}
			fmt.Println("Merchant owner_id updated to:", insertedUserID.Hex())
		}

		merchantInfo := "no merchant"
		if seedData.User.MerchantID != nil {
			merchantInfo = seedData.User.MerchantID.Hex()
		}

		fmt.Printf("%s (%s) seeded with %d permissions [Merchant: %s]\n",
			seedData.User.Email,
			seedData.User.Role,
			len(seedData.Permissions),
			merchantInfo,
		)
	}

	return nil
}
