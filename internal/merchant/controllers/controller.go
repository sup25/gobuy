package controllers

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	merchantService "github.com/sup25/gobuy/internal/merchant/services"
	"github.com/sup25/gobuy/pkg/utils"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateConnectAccountController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID, ok := c.Get("user_id")
		if !ok {
			utils.RespondWithError(c, utils.NewAppError("Unauthorized", http.StatusUnauthorized))
			return
		}

		merchantID, ok := userID.(string)
		if !ok {
			utils.RespondWithError(c, utils.NewAppError("Invalid user ID", http.StatusUnauthorized))
			return
		}

		accountID, err := merchantService.CreateConnectAccountService(ctx, merchantID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Stripe account created", gin.H{
			"account_id": accountID,
		})
	}
}

func CreateAccountLinkController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID, ok := c.Get("user_id")
		if !ok {
			utils.RespondWithError(c, utils.NewAppError("Unauthorized", http.StatusUnauthorized))
			return
		}
		merchantID := userID.(string)

		onboardingURL, err := merchantService.CreateAccountLinkService(ctx, merchantID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Onboarding link generated", gin.H{
			"url": onboardingURL,
		})
	}
}

func CheckOnboardingStatusController(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		userID, ok := c.Get("user_id")
		if !ok {
			utils.RespondWithError(c, utils.NewAppError("Unauthorized", http.StatusUnauthorized))
			return
		}
		merchantID := userID.(string)
		log.Println("merchantID from context:", merchantID)

		status, err := merchantService.CheckOnboardingStatusService(ctx, merchantID, client)
		if err != nil {
			utils.RespondWithError(c, err)
			return
		}

		utils.SendSuccess(c, http.StatusOK, "Merchant status retrieved", status)
	}
}
