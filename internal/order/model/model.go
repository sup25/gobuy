package model

import (
	"time"

	productModel "github.com/sup25/gobuy/internal/product/model"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Snapshot of product at time of order (immutable history)
type OrderItem struct {
	ProductID primitive.ObjectID            `bson:"product_id" json:"product_id"`
	Name      string                        `bson:"name" json:"name"`
	Slug      string                        `bson:"slug" json:"slug"`
	Images    []string                      `bson:"images,omitempty" json:"images,omitempty"`
	Price     float64                       `bson:"price" json:"price"` // price AT time of order
	Quantity  int                           `bson:"quantity" json:"quantity"`
	Subtotal  float64                       `bson:"subtotal" json:"subtotal"` // price * quantity
	Category  *productModel.ProductCategory `bson:"category,omitempty" json:"category,omitempty"`
}

type Order struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	OrderNumber string             `bson:"order_number" json:"order_number"` // e.g. "ORD-20250308-0001"
	CustomerID  primitive.ObjectID `bson:"customer_id" json:"customer_id"`
	MerchantID  primitive.ObjectID `bson:"merchant_id" json:"merchant_id"`
	Items       []OrderItem        `bson:"items" json:"items"` // embedded snapshots

	// Pricing summary
	Subtotal float64 `bson:"subtotal" json:"subtotal"`
	Tax      float64 `bson:"tax" json:"tax"`
	Discount float64 `bson:"discount" json:"discount"`
	Total    float64 `bson:"total" json:"total"`

	Status        string `bson:"status" json:"status"`                 // pending, confirmed, shipped, delivered, cancelled
	PaymentStatus string `bson:"payment_status" json:"payment_status"` // unpaid, paid, refunded

	ShippingAddress ShippingAddress `bson:"shipping_address" json:"shipping_address"`

	PlacedBy  *OrderUser `bson:"placed_by,omitempty" json:"placed_by,omitempty"`
	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`

	PaymentIntentID string    `bson:"payment_intent_id,omitempty" json:"payment_intent_id,omitempty"`
	ExpiresAt       time.Time `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
}

type ShippingAddress struct {
	FullName string `bson:"full_name" json:"full_name"`
	Phone    string `bson:"phone" json:"phone"`
	Street   string `bson:"street" json:"street"`
	City     string `bson:"city" json:"city"`
	State    string `bson:"state" json:"state"`
	ZipCode  string `bson:"zip_code" json:"zip_code"`
	Country  string `bson:"country" json:"country"`
}

type OrderUser struct {
	ID    primitive.ObjectID `bson:"_id" json:"id"`
	Name  string             `bson:"name" json:"name"`
	Email string             `bson:"email" json:"email"`
}
