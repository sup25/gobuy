package merchant

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/account"
	"github.com/stripe/stripe-go/v76/accountlink"
	"github.com/sup25/gobuy/config/db"
	"github.com/sup25/gobuy/internal/merchant/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// ─── Create Stripe Express Account ───────────────────────────────────────────

func CreateConnectAccountService(ctx context.Context, userID string, client *mongo.Client) (string, error) {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return "", errors.New("invalid user ID")
	}

	collection := db.OpenCollection("merchants", client)
	var merchant models.Merchant

	// query by owner_id not _id ← this is the fix
	err = collection.FindOne(ctx, bson.M{"owner_id": objID}).Decode(&merchant)
	if err != nil {
		return "", errors.New("merchant not found")
	}

	// don't create another account if already connected
	if merchant.StripeAccountID != "" {
		return merchant.StripeAccountID, nil
	}

	params := &stripe.AccountParams{
		Type:    stripe.String("express"),
		Country: stripe.String("US"),
		Email:   stripe.String(merchant.Email),
		Capabilities: &stripe.AccountCapabilitiesParams{
			CardPayments: &stripe.AccountCapabilitiesCardPaymentsParams{
				Requested: stripe.Bool(true),
			},
			Transfers: &stripe.AccountCapabilitiesTransfersParams{
				Requested: stripe.Bool(true),
			},
		},
	}

	acct, err := account.New(params)
	if err != nil {
		return "", err
	}

	// save by owner_id not _id ← also fix the update filter
	_, err = collection.UpdateOne(
		ctx,
		bson.M{"owner_id": objID},
		bson.M{"$set": bson.M{
			"stripe_account_id": acct.ID,
			"status":            models.MerchantStatusPending,
			"updated_at":        time.Now(),
		}},
	)
	if err != nil {
		return "", err
	}

	return acct.ID, nil
}

// ─── Generate Onboarding Link ─────────────────────────────────────────────────

func CreateAccountLinkService(ctx context.Context, merchantID string, client *mongo.Client) (string, error) {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

	stripeAccountID, err := GetMerchantStripeAccountByOwnerID(ctx, merchantID, client)
	if err != nil {
		return "", err
	}

	params := &stripe.AccountLinkParams{
		Account:    stripe.String(stripeAccountID),
		RefreshURL: stripe.String(os.Getenv("STRIPE_REFRESH_URL")), // https://yourapp.com/onboarding/refresh
		ReturnURL:  stripe.String(os.Getenv("STRIPE_RETURN_URL")),  // https://yourapp.com/onboarding/complete
		Type:       stripe.String("account_onboarding"),
	}

	link, err := accountlink.New(params)
	if err != nil {
		return "", err
	}

	return link.URL, nil
}

// ─── Check Onboarding Status ──────────────────────────────────────────────────

type OnboardingStatus struct {
	ChargesEnabled     bool                  `json:"charges_enabled"`
	PayoutsEnabled     bool                  `json:"payouts_enabled"`
	OnboardingComplete bool                  `json:"onboarding_complete"`
	Status             models.MerchantStatus `json:"status"`
}

func CheckOnboardingStatusService(ctx context.Context, userID string, client *mongo.Client) (*OnboardingStatus, error) {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

	collection := db.OpenCollection("merchants", client)

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	var merchant models.Merchant
	err = collection.FindOne(ctx, bson.M{"owner_id": objID}).Decode(&merchant)
	if err != nil {
		return nil, errors.New("merchant not found")
	}

	// not connected yet — return pending status instead of error
	if merchant.StripeAccountID == "" {
		return &OnboardingStatus{
			ChargesEnabled:     false,
			PayoutsEnabled:     false,
			OnboardingComplete: false,
			Status:             models.MerchantStatusPending,
		}, nil
	}

	// connected — check live status from Stripe
	acct, err := account.GetByID(merchant.StripeAccountID, nil)
	if err != nil {
		return nil, err
	}

	newStatus := models.MerchantStatusPending
	if acct.ChargesEnabled && acct.PayoutsEnabled {
		newStatus = models.MerchantStatusActive
	}

	// sync back to DB
	_, _ = collection.UpdateOne(
		ctx,
		bson.M{"owner_id": objID},
		bson.M{"$set": bson.M{
			"charges_enabled": acct.ChargesEnabled,
			"payouts_enabled": acct.PayoutsEnabled,
			"status":          newStatus,
			"updated_at":      time.Now(),
		}},
	)

	return &OnboardingStatus{
		ChargesEnabled:     acct.ChargesEnabled,
		PayoutsEnabled:     acct.PayoutsEnabled,
		OnboardingComplete: acct.ChargesEnabled && acct.PayoutsEnabled,
		Status:             newStatus,
	}, nil
}

// ─── DB Helper (also used by payment service) ─────────────────────────────────

func GetMerchantStripeAccountByOwnerID(ctx context.Context, userID string, client *mongo.Client) (string, error) {
	collection := db.OpenCollection("merchants", client)

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Println("ObjectIDFromHex error:", err)
		return "", errors.New("invalid user ID")
	}

	var merchant models.Merchant
	// query by owner_id not _id
	err = collection.FindOne(ctx, bson.M{"owner_id": objID}).Decode(&merchant)
	if err != nil {
		log.Println("FindOne error:", err)
		return "", errors.New("merchant not found")
	}

	if merchant.StripeAccountID == "" {
		log.Println("stripe_account_id is empty for merchant owner:", userID)
		return "", errors.New("merchant has not connected Stripe yet")
	}

	return merchant.StripeAccountID, nil
}

func GetMerchantStripeAccountByMerchantID(ctx context.Context, merchantID string, client *mongo.Client) (string, error) {
	collection := db.OpenCollection("merchants", client)

	objID, err := primitive.ObjectIDFromHex(merchantID)
	if err != nil {
		log.Println("ObjectIDFromHex error:", err)
		return "", errors.New("invalid merchant ID")
	}

	var merchant models.Merchant
	err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&merchant)
	if err != nil {
		log.Println("FindOne error:", err)
		return "", errors.New("merchant not found")
	}

	if merchant.StripeAccountID == "" {
		return "", errors.New("merchant has not connected Stripe yet")
	}

	return merchant.StripeAccountID, nil
}
