package stripeHandler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/transfer"
	"github.com/stripe/stripe-go/v76/webhook"
	"github.com/sup25/gobuy/config/db"
	merchantService "github.com/sup25/gobuy/internal/merchant/services"
	orderModel "github.com/sup25/gobuy/internal/order/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readconcern"
	"go.mongodb.org/mongo-driver/mongo/writeconcern"
)

func StripeWebhookHandler(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
		if secret == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "webhook not configured"})
			return
		}

		// ── 1: Read raw body ──────────────────────────────────────────
		payload, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
			return
		}

		// ── 2: Verify Stripe signature ────────────────────────────────
		sigHeader := c.GetHeader("Stripe-Signature")
		event, err := webhook.ConstructEventWithOptions(payload, sigHeader, secret, webhook.ConstructEventOptions{
			IgnoreAPIVersionMismatch: true,
		})
		if err != nil {
			log.Println("stripe webhook: signature verification failed")
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid stripe signature"})
			return
		}

		// ── 3: Handle event types ─────────────────────────────────────
		switch event.Type {

		case "payment_intent.succeeded":
			var pi stripe.PaymentIntent
			if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse payment intent"})
				return
			}
			if err := handlePaymentSucceeded(c.Request.Context(), client, pi); err != nil {
				log.Println("stripe webhook: payment succeeded handling error:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process event"})
				return
			}

		case "payment_intent.payment_failed":
			var pi stripe.PaymentIntent
			if err := json.Unmarshal(event.Data.Raw, &pi); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse payment intent"})
				return
			}
			if err := handlePaymentFailed(c.Request.Context(), client, pi); err != nil {
				log.Println("stripe webhook: payment failed handling error:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process event"})
				return
			}
		}

		// ── 4: Return 200 so Stripe stops retrying ────────────────────
		c.JSON(http.StatusOK, gin.H{"received": true})
	}
}

func parseOrderIDs(pi stripe.PaymentIntent) ([]primitive.ObjectID, error) {
	var ids []primitive.ObjectID
	for _, raw := range strings.Split(pi.Metadata["order_ids"], ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		oid, err := primitive.ObjectIDFromHex(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid order id: %s", raw)
		}
		ids = append(ids, oid)
	}
	return ids, nil
}

func runInTx(ctx context.Context, client *mongo.Client, fn func(sc mongo.SessionContext) (interface{}, error)) (interface{}, error) {
	sess, err := client.StartSession()
	if err != nil {
		return nil, err
	}
	defer sess.EndSession(ctx)
	opts := options.Transaction().
		SetReadConcern(readconcern.Snapshot()).
		SetWriteConcern(writeconcern.Majority())
	return sess.WithTransaction(ctx, fn, opts)
}

func handlePaymentSucceeded(ctx context.Context, client *mongo.Client, pi stripe.PaymentIntent) error {
	orderIDs, err := parseOrderIDs(pi)
	if err != nil {
		return err
	}
	orders := db.OpenCollection("orders", client)
	products := db.OpenCollection("products", client)

	var errs []error
	for _, orderOID := range orderIDs {
		var order orderModel.Order
		if err := orders.FindOne(ctx, bson.M{"_id": orderOID}).Decode(&order); err != nil {
			errs = append(errs, fmt.Errorf("order not found: %s", orderOID.Hex()))
			continue
		}

		// Atomically claim the order; stock changes only happen if the claim matched.
		res, err := runInTx(ctx, client, func(sc mongo.SessionContext) (interface{}, error) {
			upd, err := orders.UpdateOne(sc,
				bson.M{"_id": orderOID, "status": "pending", "payment_status": "unpaid"},
				bson.M{"$set": bson.M{
					"payment_status":    "paid",
					"status":            "confirmed",
					"payment_intent_id": pi.ID,
					"updated_at":        time.Now(),
				}},
			)
			if err != nil {
				return nil, err
			}
			if upd.MatchedCount == 0 {
				return false, nil
			}
			for _, item := range order.Items {
				if _, err := products.UpdateOne(sc,
					bson.M{"_id": item.ProductID},
					bson.M{"$inc": bson.M{"stock": -item.Quantity, "reserved_stock": -item.Quantity}},
				); err != nil {
					return nil, err
				}
			}
			return true, nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to confirm order %s: %w", orderOID.Hex(), err))
			continue
		}
		claimed, _ := res.(bool)

		if !claimed {
			// Either a duplicate delivery, or the order was cancelled/expired.
			var cur orderModel.Order
			if err := orders.FindOne(ctx, bson.M{"_id": orderOID}).Decode(&cur); err != nil {
				errs = append(errs, fmt.Errorf("order not found: %s", orderOID.Hex()))
				continue
			}
			if cur.PaymentStatus != "paid" || cur.PaymentIntentID != pi.ID {
				// Paid after expiry/cancellation: never touch stock, flag for refund/review.
				log.Printf("stripe webhook: payment %s succeeded for order %s in status %s/%s; flagged for refund",
					pi.ID, orderOID.Hex(), cur.Status, cur.PaymentStatus)
				_, err := orders.UpdateOne(ctx,
					bson.M{"_id": orderOID, "payment_status": bson.M{"$ne": "paid"}},
					bson.M{"$set": bson.M{
						"payment_status":    "paid_after_expiry",
						"needs_refund":      true,
						"payment_intent_id": pi.ID,
						"updated_at":        time.Now(),
					}},
				)
				if err != nil {
					errs = append(errs, fmt.Errorf("failed to flag order %s: %w", orderOID.Hex(), err))
				}
				continue
			}
			// Duplicate delivery: fall through so a previously failed transfer is retried
			// (the idempotency key makes this safe).
			order = cur
		}

		if err := transferToMerchant(ctx, client, order); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// transferToMerchant sends 90% of the order total (integer cents, rounded) to the
// merchant's connected account. Idempotent per order via the idempotency key.
func transferToMerchant(ctx context.Context, client *mongo.Client, order orderModel.Order) error {
	accountID, err := merchantService.GetMerchantStripeAccountByMerchantID(ctx, order.MerchantID.Hex(), client)
	if err != nil {
		return fmt.Errorf("order %s: merchant stripe account: %w", order.ID.Hex(), err)
	}
	amount := int64(math.Round(order.Total * 100 * 0.9))
	if amount <= 0 {
		return nil
	}
	params := &stripe.TransferParams{
		Amount:        stripe.Int64(amount),
		Currency:      stripe.String("usd"),
		Destination:   stripe.String(accountID),
		TransferGroup: stripe.String("order_" + order.ID.Hex()),
	}
	params.Metadata = map[string]string{
		"order_id":    order.ID.Hex(),
		"merchant_id": order.MerchantID.Hex(),
	}
	params.SetIdempotencyKey("transfer_order_" + order.ID.Hex())
	if _, err := transfer.New(params); err != nil {
		return fmt.Errorf("order %s: transfer failed: %w", order.ID.Hex(), err)
	}
	return nil
}

func handlePaymentFailed(ctx context.Context, client *mongo.Client, pi stripe.PaymentIntent) error {
	orderIDs, err := parseOrderIDs(pi)
	if err != nil {
		return err
	}
	orders := db.OpenCollection("orders", client)
	products := db.OpenCollection("products", client)

	var errs []error
	for _, orderOID := range orderIDs {
		var order orderModel.Order
		if err := orders.FindOne(ctx, bson.M{"_id": orderOID}).Decode(&order); err != nil {
			errs = append(errs, fmt.Errorf("order not found: %s", orderOID.Hex()))
			continue
		}

		_, err := runInTx(ctx, client, func(sc mongo.SessionContext) (interface{}, error) {
			upd, err := orders.UpdateOne(sc,
				bson.M{"_id": orderOID, "status": "pending", "payment_status": "unpaid"},
				bson.M{"$set": bson.M{
					"payment_status": "failed",
					"status":         "cancelled",
					"updated_at":     time.Now(),
				}},
			)
			if err != nil {
				return nil, err
			}
			if upd.MatchedCount == 0 {
				return nil, nil // already handled elsewhere; release nothing
			}
			for _, item := range order.Items {
				if _, err := products.UpdateOne(sc,
					bson.M{"_id": item.ProductID},
					bson.M{"$inc": bson.M{"reserved_stock": -item.Quantity}},
				); err != nil {
					return nil, err
				}
			}
			return nil, nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to cancel order %s: %w", orderOID.Hex(), err))
		}
	}
	return errors.Join(errs...)
}
