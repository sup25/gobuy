package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
	"github.com/sup25/gobuy/config/db"
	orderModel "github.com/sup25/gobuy/internal/order/model"
	productModel "github.com/sup25/gobuy/internal/product/model"
	userModel "github.com/sup25/gobuy/internal/user/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type OrderService struct {
	db *mongo.Database
}

type CreateOrderRequest struct {
	CustomerID      string                     `json:"customer_id"`
	ShippingAddress orderModel.ShippingAddress `json:"shipping_address"`
	Items           []OrderItemRequest         `json:"items"`
}

type OrderItemRequest struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

// ── Main Service ──────────────────────────────────────────────────────────────
func CreateOrderService(ctx context.Context, req CreateOrderRequest, client *mongo.Client, userID string, customerOID primitive.ObjectID) ([]*orderModel.Order, string, error) {

	orders, err := createOrdersInTransaction(ctx, req, client, customerOID)
	if err != nil {
		return nil, "", err
	}

	piID, clientSecret, err := createStripePaymentIntent(orders, userID)
	if err != nil {
		releaseFailedOrders(client, orders, "failed")
		return nil, "", err
	}

	orderIDs := make([]primitive.ObjectID, 0, len(orders))
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
	}

	saveCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err = db.OpenCollection("orders", client).UpdateMany(
		saveCtx,
		bson.M{"_id": bson.M{"$in": orderIDs}},
		bson.M{"$set": bson.M{
			"payment_intent_id": piID,
			"updated_at":        time.Now(),
		}},
	)
	if err != nil {
		// Without a saved payment_intent_id the webhook cannot match these orders.
		if _, cerr := paymentintent.Cancel(piID, nil); cerr != nil {
			fmt.Printf("failed to cancel payment intent %s: %v\n", piID, cerr)
		}
		releaseFailedOrders(client, orders, "failed")
		return nil, "", fmt.Errorf("failed to save payment intent on orders: %w", err)
	}

	for _, o := range orders {
		o.PaymentIntentID = piID
	}

	return orders, clientSecret, nil
}

// releaseFailedOrders cancels freshly created orders and gives their reserved
// stock back. Each order is claimed atomically (pending/unpaid -> cancelled) and
// stock is released only if the claim succeeded.
func releaseFailedOrders(client *mongo.Client, orders []*orderModel.Order, paymentStatus string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	orderCollection := db.OpenCollection("orders", client)
	productCollection := db.OpenCollection("products", client)

	for _, o := range orders {
		res := orderCollection.FindOneAndUpdate(ctx,
			bson.M{"_id": o.ID, "status": "pending", "payment_status": "unpaid"},
			bson.M{"$set": bson.M{
				"status":         "cancelled",
				"payment_status": paymentStatus,
				"updated_at":     time.Now(),
			}},
		)
		if err := res.Err(); err != nil {
			if !errors.Is(err, mongo.ErrNoDocuments) {
				fmt.Printf("failed to cancel order %s: %v\n", o.ID.Hex(), err)
			}
			continue
		}

		for _, item := range o.Items {
			if _, err := productCollection.UpdateOne(ctx,
				bson.M{"_id": item.ProductID},
				bson.M{"$inc": bson.M{"reserved_stock": -item.Quantity}},
			); err != nil {
				fmt.Printf("failed to release stock for product %s: %v\n", item.ProductID.Hex(), err)
			}
		}
	}
}

// ── Transaction ───────────────────────────────────────────────────────────────
func createOrdersInTransaction(ctx context.Context, req CreateOrderRequest, client *mongo.Client, customerOID primitive.ObjectID) ([]*orderModel.Order, error) {

	maxRetries := 3

	for attempt := 0; attempt < maxRetries; attempt++ {
		session, err := client.StartSession()
		if err != nil {
			return nil, errors.New("failed to start session")
		}

		result, err := session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			user, err := fetchUser(sessCtx, client, customerOID)
			if err != nil {
				return nil, err
			}
			merchantItems, err := groupItemsByMerchant(sessCtx, client, req.Items)
			if err != nil {
				return nil, err
			}
			expiresAt := time.Now().Add(10 * time.Minute)
			orders, err := buildAndSaveOrders(sessCtx, client, merchantItems, req.ShippingAddress, customerOID, user, expiresAt)
			if err != nil {
				return nil, err
			}
			return orders, nil
		})
		session.EndSession(ctx)

		if err == nil {
			return result.([]*orderModel.Order), nil
		}

		if isWriteConflict(err) {
			fmt.Printf("write conflict on attempt %d, retrying...\n", attempt+1)
			time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
			continue
		}

		return nil, err
	}

	return nil, errors.New("failed to create order after retries")
}

// ── Fetch User ────────────────────────────────────────────────────────────────
func fetchUser(sessCtx mongo.SessionContext, client *mongo.Client, customerOID primitive.ObjectID) (*userModel.User, error) {
	var user userModel.User
	err := db.OpenCollection("users", client).FindOne(sessCtx, bson.M{"_id": customerOID}).Decode(&user)
	if err != nil {
		return nil, errors.New("customer not found")
	}
	return &user, nil
}

// ── Group Items By Merchant ───────────────────────────────────────────────────
func groupItemsByMerchant(sessCtx mongo.SessionContext, client *mongo.Client, items []OrderItemRequest) (map[primitive.ObjectID][]orderModel.OrderItem, error) {

	merchantItems := make(map[primitive.ObjectID][]orderModel.OrderItem)

	for _, item := range items {
		productOID, err := primitive.ObjectIDFromHex(item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("invalid product id: %s", item.ProductID)
		}

		var product productModel.Product
		err = db.OpenCollection("products", client).FindOne(sessCtx, bson.M{
			"_id":    productOID,
			"status": "active",
		}).Decode(&product)
		if err != nil {
			return nil, fmt.Errorf("product not found or inactive: %s", item.ProductID)
		}

		updateResult, err := db.OpenCollection("products", client).UpdateOne(
			sessCtx,
			bson.M{
				"_id": productOID,
				"$expr": bson.M{
					"$gte": bson.A{
						bson.M{"$subtract": bson.A{
							"$stock",
							bson.M{"$ifNull": bson.A{"$reserved_stock", 0}},
						}},
						item.Quantity,
					},
				},
			},
			bson.M{"$inc": bson.M{"reserved_stock": item.Quantity}},
		)
		if err != nil {
			// ← return raw error so write conflict can be detected upstream
			return nil, fmt.Errorf("write_conflict: failed to reserve stock: %s: %w", item.ProductID, err)
		}
		if updateResult.MatchedCount == 0 {
			// ← this is genuinely out of stock
			return nil, fmt.Errorf("'%s' just went out of stock, please remove it from your cart", product.Name)
		}

		merchantItems[product.MerchantID] = append(merchantItems[product.MerchantID], orderModel.OrderItem{
			ProductID: product.ID,
			Name:      product.Name,
			Slug:      product.Slug,
			Images:    product.Images,
			Price:     product.Price,
			Quantity:  item.Quantity,
			Subtotal:  product.Price * float64(item.Quantity),
			Category:  product.Category,
		})
	}

	return merchantItems, nil
}

// ── Build & Save Orders ───────────────────────────────────────────────────────
func buildAndSaveOrders(sessCtx mongo.SessionContext, client *mongo.Client, merchantItems map[primitive.ObjectID][]orderModel.OrderItem, shippingAddress orderModel.ShippingAddress, customerOID primitive.ObjectID, user *userModel.User, expiresAt time.Time) ([]*orderModel.Order, error) {

	var orders []*orderModel.Order

	for merchantID, items := range merchantItems {
		var subtotal float64
		for _, item := range items {
			subtotal += item.Subtotal
		}

		tax := subtotal * 0.10
		total := subtotal + tax

		order := &orderModel.Order{
			ID:              primitive.NewObjectID(),
			OrderNumber:     generateOrderNumber(),
			CustomerID:      customerOID,
			MerchantID:      merchantID,
			Items:           items,
			Subtotal:        subtotal,
			Tax:             tax,
			Discount:        0.0,
			Total:           total,
			Status:          "pending",
			PaymentStatus:   "unpaid",
			ShippingAddress: shippingAddress,
			PlacedBy: &orderModel.OrderUser{
				ID:    user.ID,
				Name:  user.Name,
				Email: user.Email,
			},
			ExpiresAt: expiresAt, // ← same value for all orders
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		_, err := db.OpenCollection("orders", client).InsertOne(sessCtx, order)
		if err != nil {
			return nil, fmt.Errorf("failed to save order for merchant: %s", merchantID.Hex())
		}

		orders = append(orders, order)
	}

	return orders, nil
}

// ── Stripe Payment Intent ─────────────────────────────────────────────────────
func createStripePaymentIntent(orders []*orderModel.Order, userID string) (string, string, error) {

	var orderIDs []string
	var grandTotal float64
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID.Hex())
		grandTotal += o.Total
	}

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(int64(grandTotal * 100)),
		Currency: stripe.String("usd"),
		Metadata: map[string]string{
			"order_ids":   strings.Join(orderIDs, ","),
			"customer_id": userID,
		},
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return "", "", fmt.Errorf("failed to create payment intent: %w", err)
	}

	return pi.ID, pi.ClientSecret, nil
}

func generateOrderNumber() string {
	return fmt.Sprintf("ORD-%s-%d",
		time.Now().Format("20060102"),
		time.Now().UnixNano()%10000,
	)
}

// ReserveStockForTest exposes stock reservation for testing only
func ReserveStockForTest(ctx context.Context, client *mongo.Client, items []OrderItemRequest) (map[primitive.ObjectID][]orderModel.OrderItem, error) {

	maxRetries := 3

	for attempt := 0; attempt < maxRetries; attempt++ {
		session, err := client.StartSession()
		if err != nil {
			return nil, err
		}

		var result map[primitive.ObjectID][]orderModel.OrderItem
		_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (interface{}, error) {
			merchantItems, err := groupItemsByMerchant(sessCtx, client, items)
			if err != nil {
				return nil, err
			}
			result = merchantItems
			return merchantItems, nil
		})
		session.EndSession(ctx)

		if err == nil {
			return result, nil
		}

		// if write conflict — retry
		if isWriteConflict(err) {
			fmt.Printf("write conflict on attempt %d, retrying...\n", attempt+1)
			time.Sleep(time.Duration(attempt+1) * 10 * time.Millisecond)
			continue
		}

		// any other error — return immediately
		return nil, err
	}

	return nil, fmt.Errorf("failed to reserve stock after %d attempts", maxRetries)
}

func isWriteConflict(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "WriteConflict") ||
		strings.Contains(errStr, "write conflict") ||
		strings.Contains(errStr, "write_conflict") || // ← catch our wrapped error
		strings.Contains(errStr, "112")
}
