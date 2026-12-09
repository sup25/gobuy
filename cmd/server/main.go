package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v76"
	"github.com/sup25/gobuy/config/db"
	"github.com/sup25/gobuy/internal/order/job"

	privateRoutes "github.com/sup25/gobuy/routes/private"
	publicRoutes "github.com/sup25/gobuy/routes/public"
)

func main() {
	if err := db.Connect(); err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	router := gin.Default()

	// CORS setup
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173", "https://6dvt25.csb.app"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health routes
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"project": "gobuy-server",
			"status":  "running successfully!",
		})
	})
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	// Mongo client
	mongoClient := db.Client

	// Seed admin and manager
	if err := db.SeedAdminAndManager(mongoClient); err != nil {
		log.Fatal("Failed to seed admin/manager:", err)
	}

	// Create indexes
	if err := db.CreateIndexes(mongoClient); err != nil {
		log.Fatal("Index creation failed:", err)
	}
	// Start expiry job
	expiryJob := job.NewExpiryJob(mongoClient)
	expiryJob.Start()

	//Stripe
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")

	// Register routes
	publicRoutes.PublicRoute(router, mongoClient)
	privateRoutes.PrivateRoute(router, mongoClient)

	// Start server
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
