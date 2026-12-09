package job

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/sup25/gobuy/config/db"
	orderModel "github.com/sup25/gobuy/internal/order/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type ExpiryJob struct {
	client *mongo.Client
}

func NewExpiryJob(client *mongo.Client) *ExpiryJob {
	return &ExpiryJob{client: client}
}

func (j *ExpiryJob) Start() {
	go func() {
		for {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			j.release(ctx)
			cancel()
			time.Sleep(1 * time.Minute)
		}
	}()
}

func (j *ExpiryJob) release(ctx context.Context) {
	orderCollection := db.OpenCollection("orders", j.client)
	productCollection := db.OpenCollection("products", j.client)

	cursor, err := orderCollection.Find(ctx, bson.M{
		"status":         "pending",
		"payment_status": "unpaid",
		"expires_at":     bson.M{"$lt": time.Now()},
	})
	if err != nil {
		log.Println("expiry job error:", err)
		return
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var order orderModel.Order
		if err := cursor.Decode(&order); err != nil {
			continue
		}

		// Atomically claim the order. If the webhook paid it (or anything else
		// changed it) in the meantime, the claim fails and stock is untouched.
		claim := orderCollection.FindOneAndUpdate(ctx,
			bson.M{"_id": order.ID, "status": "pending", "payment_status": "unpaid"},
			bson.M{"$set": bson.M{
				"status":         "cancelled",
				"payment_status": "expired",
				"updated_at":     time.Now(),
			}},
		)
		if err := claim.Err(); err != nil {
			if !errors.Is(err, mongo.ErrNoDocuments) {
				log.Println("failed to claim expired order:", err)
			}
			continue
		}

		for _, item := range order.Items {
			_, err := productCollection.UpdateOne(ctx,
				bson.M{"_id": item.ProductID},
				bson.M{"$inc": bson.M{"reserved_stock": -item.Quantity}},
			)
			if err != nil {
				log.Println("failed to restore stock:", err)
			}
		}
	}
}
