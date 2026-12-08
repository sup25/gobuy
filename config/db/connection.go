package db

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

var (
	Client *mongo.Client
	dbName string

	connectMu sync.Mutex
)

// init only loads .env so that package-level variables in other packages
// (e.g. SECRET_KEY in pkg/utils) see the environment. It never connects or exits.
func init() {
	// try multiple paths so it works both normally and in tests
	paths := []string{
		".env",
		"../../.env",
		"../../../.env",
	}

	for _, path := range paths {
		if err := godotenv.Load(path); err == nil {
			break // loaded successfully
		}
	}
}

// Connect opens the MongoDB connection using DATABASE_NAME and MONGODB_URI.
// It returns an error instead of exiting, and is safe to call more than once.
func Connect() error {
	connectMu.Lock()
	defer connectMu.Unlock()

	if Client != nil {
		return nil
	}

	name := os.Getenv("DATABASE_NAME")
	if name == "" {
		return errors.New("DATABASE_NAME not set")
	}

	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		return errors.New("MONGODB_URI not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("mongo connect: %w", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return fmt.Errorf("mongo ping: %w", err)
	}

	dbName = name
	Client = client
	fmt.Println("MongoDB connected")
	return nil
}

func DBInstance() *mongo.Client {
	return Client
}

func OpenCollection(collectionName string, client *mongo.Client) *mongo.Collection {
	if client == nil {
		client = Client
	}
	collection := client.Database(dbName).Collection(collectionName)
	if collection == nil {
		log.Fatalf("Failed to open collection: %s", collectionName)
	}
	return collection
}
