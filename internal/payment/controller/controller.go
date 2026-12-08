package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	paymentService "github.com/sup25/gobuy/internal/payment/services"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/mongo"
)

type createPaymentIntentRequest struct {
	MerchantID string `json:"merchant_id"`
	Amount     int64  `json:"amount"`
}

// CreatePaymentIntentController creates a Stripe PaymentIntent for a merchant.
// WARNING: the amount and merchant_id come from the client and are NOT trusted.
// The amount must not be used for real payments; derive it on the server instead.
func CreatePaymentIntentController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createPaymentIntentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.RespondWithError(c, err)
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		clientSecret, stripeAccountID, err := paymentService.CreatePaymentIntentService(ctx, req.MerchantID, req.Amount, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Payment intent created", gin.H{
			"client_secret":     clientSecret,
			"stripe_account_id": stripeAccountID,
		})
	}
}
