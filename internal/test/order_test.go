package order_test

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sup25/gobuy/config/db"
	orderService "github.com/sup25/gobuy/internal/order/service"
	productModel "github.com/sup25/gobuy/internal/product/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	testStock    = 5  // units seeded on the dedicated test product
	testAttempts = 10 // concurrent single-unit reservations; exactly testStock must succeed

	// Error text returned by ReserveStockForTest once its write-conflict retries are used up.
	// A failed attempt is rolled back, so reserving again cannot double-count stock.
	retriesExhaustedMsg = "failed to reserve stock after"
	maxReserveCalls     = 50 // test-level cap on re-running an exhausted reservation
)

// requireSafeEnv skips the test unless the caller opts in with RUN_DB_TESTS=1, a database
// is configured, and this is not production. The explicit opt-in means a developer .env
// pointing at a dev or shared database is never written to by accident.
// .env is loaded by config/db's init (without overriding existing variables), so these checks see
// the same values the database connection uses.
func requireSafeEnv(t *testing.T) {
	t.Helper()

	if os.Getenv("RUN_DB_TESTS") != "1" {
		t.Skip("RUN_DB_TESTS=1 not set; skipping stock reservation test that writes to the database")
	}
	if os.Getenv("MONGODB_URI") == "" {
		t.Skip("MONGODB_URI not set; skipping stock reservation test")
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("ENV")), "production") {
		t.Skip("ENV is production; refusing to run a test that writes to the database")
	}
}

// newTestProductID returns an ObjectID whose hex form cannot contain "112". The service's
// write-conflict check is a substring match, and the product ID appears in its error text.
func newTestProductID() primitive.ObjectID {
	for {
		id := primitive.NewObjectID()
		if !strings.Contains(id.Hex(), "112") {
			return id
		}
	}
}

// reserveWithRetry calls ReserveStockForTest again if its own write-conflict retries ran out.
// Each failed call is rolled back, so re-running it cannot reserve stock twice.
func reserveWithRetry(ctx context.Context, client *mongo.Client, items []orderService.OrderItemRequest) error {
	var err error
	for call := 0; call < maxReserveCalls; call++ {
		_, err = orderService.ReserveStockForTest(ctx, client, items)
		if err == nil || !strings.Contains(err.Error(), retriesExhaustedMsg) {
			return err
		}
		time.Sleep(time.Duration(call+1) * time.Millisecond)
	}
	return err
}

// TestStockReservationConcurrent inserts its own product with known stock, fires
// concurrent reservations at it, and checks that reservations never exceed stock.
// It calls ReserveStockForTest directly, so there is no Stripe or HTTP involved.
//
// To run it, set all of these (see requireSafeEnv):
//
//	RUN_DB_TESTS=1   explicit opt-in to writing to the database
//	MONGODB_URI=...  a MongoDB replica set (transactions require one), e.g. a local test instance
//	DATABASE_NAME=...
//
// ENV=production always skips. The test product is removed in t.Cleanup.
// Without the opt-in it is skipped, so a plain `go test ./...` never writes to the database.
func TestStockReservationConcurrent(t *testing.T) {
	requireSafeEnv(t)

	if err := db.Connect(); err != nil {
		t.Fatalf("failed to connect to database (RUN_DB_TESTS=1 was set): %v", err)
	}
	client := db.DBInstance()
	products := db.OpenCollection("products", client)

	productID := newTestProductID()
	now := time.Now()
	product := productModel.Product{
		ID: productID,
		// Fixed name: reservation error messages include it, and a hex ID could
		// contain "112", which the write-conflict check would misread.
		Name:       "concurrency-test-product",
		Price:      1.0,
		Stock:      testStock,
		Slug:       "concurrency-test-" + productID.Hex(),
		Status:     "active",
		CategoryID: primitive.NewObjectID(),
		MerchantID: primitive.NewObjectID(),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Register cleanup before inserting so a partially failed run still removes the product.
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		res, err := products.DeleteOne(ctx, bson.M{"_id": productID})
		if err != nil {
			t.Errorf("failed to delete test product %s: %v", productID.Hex(), err)
			return
		}
		if res.DeletedCount != 1 {
			t.Errorf("test product %s was not removed (deleted %d)", productID.Hex(), res.DeletedCount)
		}
	})

	insertCtx, cancelInsert := context.WithTimeout(context.Background(), 10*time.Second)
	_, err := products.InsertOne(insertCtx, product)
	cancelInsert()
	require.NoError(t, err, "failed to insert test product")

	var wg sync.WaitGroup
	errs := make([]error, testAttempts)
	for i := 0; i < testAttempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			errs[i] = reserveWithRetry(ctx, client, []orderService.OrderItemRequest{
				{ProductID: productID.Hex(), Quantity: 1},
			})
		}(i)
	}
	wg.Wait()

	successCount := 0
	for i, err := range errs {
		switch {
		case err == nil:
			successCount++
		case strings.Contains(err.Error(), "went out of stock"):
			// expected once the stock is used up
		default:
			t.Errorf("attempt %d: unexpected error: %v", i, err)
		}
	}

	assert.Equal(t, testStock, successCount, "successful reservations should equal seeded stock")

	readCtx, cancelRead := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelRead()

	var stored productModel.Product
	require.NoError(t, products.FindOne(readCtx, bson.M{"_id": productID}).Decode(&stored))
	assert.LessOrEqual(t, stored.ReservedStock, stored.Stock, "reserved_stock must never exceed stock")
	assert.Equal(t, successCount, stored.ReservedStock, "reserved_stock should match successful reservations")
}
