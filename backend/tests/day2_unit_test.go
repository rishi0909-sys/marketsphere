package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/config"
	"github.com/marketsphere/backend/internal/handlers"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/routes"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- In-memory mock repositories for Day 2 unit tests ---

type mockWishlistRepo struct {
	items map[uuid.UUID]*models.Wishlist
}

func newMockWishlistRepo() *mockWishlistRepo {
	return &mockWishlistRepo{items: make(map[uuid.UUID]*models.Wishlist)}
}

func (m *mockWishlistRepo) ListByUserID(_ context.Context, userID uuid.UUID) ([]models.Wishlist, error) {
	var out []models.Wishlist
	for _, item := range m.items {
		if item.UserID == userID {
			out = append(out, *item)
		}
	}
	return out, nil
}

func (m *mockWishlistRepo) FindByUserAndProduct(_ context.Context, userID, productID uuid.UUID) (*models.Wishlist, error) {
	for _, item := range m.items {
		if item.UserID == userID && item.ProductID == productID {
			return item, nil
		}
	}
	return nil, nil
}

func (m *mockWishlistRepo) Create(_ context.Context, item *models.Wishlist) error {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	m.items[item.ID] = item
	return nil
}

func (m *mockWishlistRepo) DeleteByUserAndProduct(_ context.Context, userID, productID uuid.UUID) (int64, error) {
	for id, item := range m.items {
		if item.UserID == userID && item.ProductID == productID {
			delete(m.items, id)
			return 1, nil
		}
	}
	return 0, nil
}

type mockOrderRepo struct {
	orders      map[uuid.UUID]*models.Order
	productRepo *mockProductRepo
}

func newMockOrderRepo(productRepo *mockProductRepo) *mockOrderRepo {
	return &mockOrderRepo{
		orders:      make(map[uuid.UUID]*models.Order),
		productRepo: productRepo,
	}
}

func (m *mockOrderRepo) PurchaseProduct(_ context.Context, buyerID, productID uuid.UUID) (*models.Order, error) {
	product, err := m.productRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, utils.NewAppError(http.StatusNotFound, "product not found")
	}
	if product.SellerID == buyerID {
		return nil, utils.NewAppError(http.StatusBadRequest, "you cannot purchase your own listing")
	}
	if product.Status != models.StatusActive {
		return nil, utils.NewAppError(http.StatusConflict, "product is no longer available for purchase")
	}
	product.Status = models.StatusSold
	order := &models.Order{
		ID:        uuid.New(),
		BuyerID:   buyerID,
		SellerID:  product.SellerID,
		ProductID: product.ID,
		Amount:    product.Price,
		Status:    models.OrderStatusCompleted,
	}
	m.orders[order.ID] = order
	return order, nil
}

func (m *mockOrderRepo) ListByBuyerID(_ context.Context, buyerID uuid.UUID) ([]models.Order, error) {
	var out []models.Order
	for _, o := range m.orders {
		if o.BuyerID == buyerID {
			out = append(out, *o)
		}
	}
	return out, nil
}

func (m *mockOrderRepo) ListBySellerID(_ context.Context, sellerID uuid.UUID) ([]models.Order, error) {
	var out []models.Order
	for _, o := range m.orders {
		if o.SellerID == sellerID {
			out = append(out, *o)
		}
	}
	return out, nil
}

func (m *mockOrderRepo) Count(_ context.Context) (int64, error) {
	return int64(len(m.orders)), nil
}

type day2TestEnv struct {
	router     http.Handler
	jwtManager *utils.JWTManager
	userRepo   *mockUserRepo
	catID      uuid.UUID
}

func setupDay2Router() *day2TestEnv {
	cfg := &config.Config{
		AppEnv:             "test",
		JWTSecret:          "test-secret-key",
		JWTExpirationHours: 24,
	}
	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpirationHours)

	userRepo := newMockUserRepo()
	catRepo := newMockCategoryRepo()
	prodRepo := newMockProductRepo()
	wishlistRepo := newMockWishlistRepo()
	orderRepo := newMockOrderRepo(prodRepo)

	var catID uuid.UUID
	for id := range catRepo.categories {
		catID = id
		break
	}

	h := routes.Handlers{
		Health:   handlers.NewHealthHandler(nil),
		Auth:     handlers.NewAuthHandler(services.NewAuthService(userRepo, jwtManager)),
		Category: handlers.NewCategoryHandler(services.NewCategoryService(catRepo)),
		Product:  handlers.NewProductHandler(services.NewProductService(prodRepo, catRepo)),
		Wishlist: handlers.NewWishlistHandler(services.NewWishlistService(wishlistRepo, prodRepo)),
		Order:    handlers.NewOrderHandler(services.NewOrderService(orderRepo)),
		Admin:    handlers.NewAdminHandler(services.NewAdminService(userRepo, prodRepo, orderRepo)),
	}

	return &day2TestEnv{
		router:     routes.SetupRouter(cfg, jwtManager, h),
		jwtManager: jwtManager,
		userRepo:   userRepo,
		catID:      catID,
	}
}

func (e *day2TestEnv) createUserToken(t *testing.T, name, email string, role models.Role) (uuid.UUID, string) {
	t.Helper()
	u := &models.User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: "hashed",
		Role:         role,
	}
	require.NoError(t, e.userRepo.Create(u))
	tok, err := e.jwtManager.GenerateToken(u)
	require.NoError(t, err)
	return u.ID, tok
}

func (e *day2TestEnv) createProduct(t *testing.T, token, title, price string) uuid.UUID {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"title":       title,
		"description": "High quality item in excellent condition for testing.",
		"price":       price,
		"category_id": e.catID.String(),
		"image_url":   "https://example.com/item.jpg",
		"condition":   "LIKE_NEW",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var resp struct {
		Data models.Product `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp.Data.ID
}

func TestDay2_Wishlist(t *testing.T) {
	env := setupDay2Router()
	_, sellerToken := env.createUserToken(t, "Seller", "seller@test.com", models.RoleUser)
	_, buyerToken := env.createUserToken(t, "Buyer", "buyer@test.com", models.RoleUser)
	productID := env.createProduct(t, sellerToken, "Noise Cancelling Headphones", "199.99")

	// Unauthorized access
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wishlist", nil)
	w := httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// Add product to wishlist
	req = httptest.NewRequest(http.MethodPost, "/api/v1/wishlist/"+productID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Duplicate wishlist entry -> 409 Conflict
	req = httptest.NewRequest(http.MethodPost, "/api/v1/wishlist/"+productID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusConflict, w.Code)

	// Remove product from wishlist
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/wishlist/"+productID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDay2_Orders(t *testing.T) {
	env := setupDay2Router()
	_, sellerToken := env.createUserToken(t, "Seller", "seller@test.com", models.RoleUser)
	_, buyerToken := env.createUserToken(t, "Buyer", "buyer@test.com", models.RoleUser)
	productID := env.createProduct(t, sellerToken, "Vintage Film Camera", "250.00")

	// 1. Purchase own product -> 400
	ownBody, _ := json.Marshal(map[string]string{"product_id": productID.String()})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(ownBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+sellerToken)
	w := httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	// 2. Purchase nonexistent product -> 404
	missingBody, _ := json.Marshal(map[string]string{"product_id": uuid.New().String()})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(missingBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)

	// 3. Successful purchase -> 201
	buyBody, _ := json.Marshal(map[string]string{"product_id": productID.String()})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(buyBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	// 4. Purchase already-sold product -> 409 Conflict
	req = httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(buyBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusConflict, w.Code)

	// 5. Buyer purchase history
	req = httptest.NewRequest(http.MethodGet, "/api/v1/orders/purchases", nil)
	req.Header.Set("Authorization", "Bearer "+buyerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var purchasesResp struct {
		Data []models.Order `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &purchasesResp))
	assert.Len(t, purchasesResp.Data, 1)
	assert.Equal(t, "250.00", purchasesResp.Data[0].Amount.StringFixed(2))

	// 6. Seller order history
	req = httptest.NewRequest(http.MethodGet, "/api/v1/orders/sales", nil)
	req.Header.Set("Authorization", "Bearer "+sellerToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var salesResp struct {
		Data []models.Order `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &salesResp))
	assert.Len(t, salesResp.Data, 1)
}

func TestDay2_Admin(t *testing.T) {
	env := setupDay2Router()
	_, userToken := env.createUserToken(t, "Normal User", "user@test.com", models.RoleUser)
	_, adminToken := env.createUserToken(t, "Admin User", "admin@test.com", models.RoleAdmin)
	productID := env.createProduct(t, userToken, "Standing Desk", "350.00")

	// Normal user forbidden from admin endpoints
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/stats", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	w := httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// Admin can access stats
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/stats", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// Admin can list products
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/products", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// Admin can archive a product
	archiveBody, _ := json.Marshal(map[string]string{"status": "ARCHIVED"})
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/admin/products/"+productID.String()+"/status", bytes.NewReader(archiveBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var archivedResp struct {
		Data models.Product `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &archivedResp))
	assert.Equal(t, models.StatusArchived, archivedResp.Data.Status)

	// Admin cannot manually set status to SOLD
	soldBody, _ := json.Marshal(map[string]string{"status": "SOLD"})
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/admin/products/"+productID.String()+"/status", bytes.NewReader(soldBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	env.router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
