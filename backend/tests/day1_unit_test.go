package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/config"
	"github.com/marketsphere/backend/internal/handlers"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/routes"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- In-memory mock repositories for Day 1 unit tests ---

type mockUserRepo struct {
	users map[uuid.UUID]*models.User
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[uuid.UUID]*models.User)}
}

func (m *mockUserRepo) Create(u *models.User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepo) FindByEmail(email string) (*models.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockUserRepo) FindByID(id uuid.UUID) (*models.User, error) {
	return m.users[id], nil
}

func (m *mockUserRepo) Count() (int64, error) {
	return int64(len(m.users)), nil
}

type mockCategoryRepo struct {
	categories map[uuid.UUID]*models.Category
}

func newMockCategoryRepo() *mockCategoryRepo {
	id := uuid.New()
	return &mockCategoryRepo{
		categories: map[uuid.UUID]*models.Category{
			id: {ID: id, Name: "Electronics"},
		},
	}
}

func (m *mockCategoryRepo) ListAll() ([]models.Category, error) {
	out := make([]models.Category, 0, len(m.categories))
	for _, c := range m.categories {
		out = append(out, *c)
	}
	return out, nil
}

func (m *mockCategoryRepo) FindByID(id uuid.UUID) (*models.Category, error) {
	return m.categories[id], nil
}

type mockProductRepo struct {
	products map[uuid.UUID]*models.Product
}

func newMockProductRepo() *mockProductRepo {
	return &mockProductRepo{products: make(map[uuid.UUID]*models.Product)}
}

func (m *mockProductRepo) Create(p *models.Product) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	m.products[p.ID] = p
	return nil
}

func (m *mockProductRepo) FindByID(id uuid.UUID) (*models.Product, error) {
	return m.products[id], nil
}

func (m *mockProductRepo) List(_ repositories.ProductFilter) ([]models.Product, int64, error) {
	out := make([]models.Product, 0, len(m.products))
	for _, p := range m.products {
		if p.Status == models.StatusActive {
			out = append(out, *p)
		}
	}
	return out, int64(len(out)), nil
}

func (m *mockProductRepo) Update(p *models.Product) error {
	m.products[p.ID] = p
	return nil
}

func (m *mockProductRepo) Delete(id uuid.UUID) error {
	delete(m.products, id)
	return nil
}

func (m *mockProductRepo) CountByStatus(status models.ProductStatus) (int64, error) {
	var count int64
	for _, p := range m.products {
		if p.Status == status {
			count++
		}
	}
	return count, nil
}

func setupDay1Router() (*routes.Handlers, http.Handler, uuid.UUID) {
	cfg := &config.Config{
		AppEnv:             "test",
		JWTSecret:          "test-secret-key",
		JWTExpirationHours: 24,
	}
	jwtManager := utils.NewJWTManager(cfg.JWTSecret, cfg.JWTExpirationHours)

	userRepo := newMockUserRepo()
	catRepo := newMockCategoryRepo()
	prodRepo := newMockProductRepo()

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
	}
	router := routes.SetupRouter(cfg, jwtManager, h)
	return &h, router, catID
}

func TestDay1_HealthAndCategories(t *testing.T) {
	_, router, _ := setupDay1Router()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	req = httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDay1_AuthAndProductCRUD(t *testing.T) {
	_, router, catID := setupDay1Router()

	// 1. Register user
	regBody, _ := json.Marshal(map[string]string{
		"name":     "Alice Seller",
		"email":    "alice@example.com",
		"password": "Password123!",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var regResp struct {
		Success bool `json:"success"`
		Data    struct {
			AccessToken string      `json:"access_token"`
			User        models.User `json:"user"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &regResp))
	assert.True(t, regResp.Success)
	assert.NotEmpty(t, regResp.Data.AccessToken)
	token := regResp.Data.AccessToken

	// 2. Unauthorized /me should fail
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	// 3. Authorized /me should succeed
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// 4. Create product
	prodBody, _ := json.Marshal(map[string]string{
		"title":       "Mechanical Keyboard",
		"description": "Gently used 75% mechanical keyboard with tactile switches.",
		"price":       "129.99",
		"category_id": catID.String(),
		"image_url":   "https://example.com/keyboard.jpg",
		"condition":   "LIKE_NEW",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewReader(prodBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var prodResp struct {
		Data models.Product `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &prodResp))
	productID := prodResp.Data.ID
	assert.Equal(t, "129.99", prodResp.Data.Price.StringFixed(2))

	// 5. Register second user and verify ownership protection on PUT/DELETE
	regBody2, _ := json.Marshal(map[string]string{
		"name":     "Bob Buyer",
		"email":    "bob@example.com",
		"password": "Password123!",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody2))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)

	var regResp2 struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &regResp2))
	bobToken := regResp2.Data.AccessToken

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/products/"+productID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+bobToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// 6. Owner deletes product
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/products/"+productID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
