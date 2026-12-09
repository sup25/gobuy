package services

import (
	"context"
	"os"

	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/paymentintent"
	merchantService "github.com/sup25/gobuy/internal/merchant/services"
	"go.mongodb.org/mongo-driver/mongo"
)

// CreatePaymentIntentService creates a Stripe PaymentIntent on the merchant's connected account.
// WARNING: amount comes from the client and is NOT trusted; it must be derived on the server.
func CreatePaymentIntentService(ctx context.Context, merchantID string, amount int64, client *mongo.Client) (string, string, error) {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

	stripeAccountID, err := merchantService.GetMerchantStripeAccountByMerchantID(ctx, merchantID, client)
	if err != nil {
		return "", "", err
	}

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(amount),
		Currency: stripe.String("usd"),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
		Params: stripe.Params{
			Metadata: map[string]string{
				"merchant_id": merchantID,
			},
			StripeAccount: stripe.String(stripeAccountID),
		},
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return "", "", err
	}

	return pi.ClientSecret, stripeAccountID, nil // ✅ return both
}
