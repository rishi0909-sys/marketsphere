package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/marketsphere/backend/internal/config"
	"github.com/marketsphere/backend/internal/database"
	"github.com/marketsphere/backend/internal/handlers"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/routes"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// TestIntegration_ConcurrentPurchase verifies PostgreSQL transaction-safe purchasing
// with SELECT ... FOR UPDATE row locking. Requires TEST_DATABASE_URL to be set.
func TestIntegration_ConcurrentPurchase(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	require.NoError(t, database.RunMigrations(db, "../migrations"))

	// Clean tables for isolated test run
	require.NoError(t, db.Exec("TRUNCATE TABLE orders, wishlists, products, categories, users CASCADE").Error)

	cfg := &config.Config{
		AppEnv:             "test",
		JWTSecret:          "integration-test-secret",
		JWTExpirationHours: 24,
	}
	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpirationHours)

	userRepo := repositories.NewUserRepository(db)
	catRepo := repositories.NewCategoryRepository(db)
	prodRepo := repositories.NewProductRepository(db)
	wishlistRepo := repositories.NewWishlistRepository(db)
	orderRepo := repositories.NewOrderRepository(db)

	router := routes.SetupRouter(cfg, jwtManager, routes.Handlers{
		Health:   handlers.NewHealthHandler(db),
		Auth:     handlers.NewAuthHandler(services.NewAuthService(userRepo, jwtManager)),
		Category: handlers.NewCategoryHandler(services.NewCategoryService(catRepo)),
		Product:  handlers.NewProductHandler(services.NewProductService(prodRepo, catRepo)),
		Wishlist: handlers.NewWishlistHandler(services.NewWishlistService(wishlistRepo, prodRepo)),
		Order:    handlers.NewOrderHandler(services.NewOrderService(orderRepo)),
		Admin:    handlers.NewAdminHandler(services.NewAdminService(userRepo, prodRepo, orderRepo)),
	})

	// Seed seller, 2 buyers, category, and 1 product
	seller := &models.User{Name: "Seller", Email: "seller@int.test", PasswordHash: "x", Role: models.RoleUser}
	buyer1 := &models.User{Name: "Buyer1", Email: "buyer1@int.test", PasswordHash: "x", Role: models.RoleUser}
	buyer2 := &models.User{Name: "Buyer2", Email: "buyer2@int.test", PasswordHash: "x", Role: models.RoleUser}
	require.NoError(t, db.Create(seller).Error)
	require.NoError(t, db.Create(buyer1).Error)
	require.NoError(t, db.Create(buyer2).Error)

	cat := &models.Category{Name: "Electronics"}
	require.NoError(t, db.Create(cat).Error)

	product := &models.Product{
		SellerID:    seller.ID,
		CategoryID:  cat.ID,
		Title:       "Limited Edition Console",
		Description: "Brand new sealed console for concurrency test.",
		Price:       decimal.RequireFromString("499.99"),
		ImageURL:    "https://example.com/console.jpg",
		Condition:   models.ConditionNew,
		Status:      models.StatusActive,
	}
	require.NoError(t, db.Create(product).Error)

	tok1, err := jwtManager.GenerateToken(buyer1)
	require.NoError(t, err)
	tok2, err := jwtManager.GenerateToken(buyer2)
	require.NoError(t, err)

	// Fire two simultaneous purchase requests
	tokens := []string{tok1, tok2}
	results := make([]int, len(tokens))
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i, tok := range tokens {
		wg.Add(1)
		go func(idx int, token string) {
			defer wg.Done()
			<-start
			body, _ := json.Marshal(map[string]string{"product_id": product.ID.String()})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			results[idx] = w.Code
		}(i, tok)
	}

	close(start)
	wg.Wait()

	createdCount := 0
	conflictCount := 0
	for _, code := range results {
		switch code {
		case http.StatusCreated:
			createdCount++
		case http.StatusConflict:
			conflictCount++
		}
	}

	assert.Equal(t, 1, createdCount, "exactly one concurrent purchase must succeed")
	assert.Equal(t, 1, conflictCount, "the second concurrent purchase must receive 409 Conflict")

	var orderCount int64
	require.NoError(t, db.Model(&models.Order{}).Where("product_id = ?", product.ID).Count(&orderCount).Error)
	assert.Equal(t, int64(1), orderCount, "only one order record must exist in PostgreSQL")

	var updatedProduct models.Product
	require.NoError(t, db.First(&updatedProduct, "id = ?", product.ID).Error)
	assert.Equal(t, models.StatusSold, updatedProduct.Status)
}
