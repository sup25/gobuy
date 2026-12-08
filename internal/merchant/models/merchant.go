package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type MerchantStatus string

const (
	MerchantStatusPending  MerchantStatus = "pending"  // just registered, not onboarded
	MerchantStatusActive   MerchantStatus = "active"   // onboarding complete, can receive payments
	MerchantStatusInactive MerchantStatus = "inactive" // disabled
)

type Merchant struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name            string             `bson:"name" json:"name"`
	Email           string             `bson:"email" json:"email"`
	OwnerID         primitive.ObjectID `bson:"owner_id" json:"owner_id"` // links to User._id (RoleMerchantAdmin)
	StripeAccountID string             `bson:"stripe_account_id,omitempty" json:"stripe_account_id,omitempty"`
	Status          MerchantStatus     `bson:"status" json:"status"`
	ChargesEnabled  bool               `bson:"charges_enabled" json:"charges_enabled"`
	PayoutsEnabled  bool               `bson:"payouts_enabled" json:"payouts_enabled"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
}

type MerchantResponse struct {
	ID             primitive.ObjectID `json:"id"`
	Name           string             `json:"name"`
	Email          string             `json:"email"`
	Status         MerchantStatus     `json:"status"`
	ChargesEnabled bool               `json:"charges_enabled"`
	PayoutsEnabled bool               `json:"payouts_enabled"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

func (m *Merchant) ToResponse() MerchantResponse {
	return MerchantResponse{
		ID:             m.ID,
		Name:           m.Name,
		Email:          m.Email,
		Status:         m.Status,
		ChargesEnabled: m.ChargesEnabled,
		PayoutsEnabled: m.PayoutsEnabled,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}
