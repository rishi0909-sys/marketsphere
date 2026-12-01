package routes

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/marketsphere/backend/internal/config"
	"github.com/marketsphere/backend/internal/handlers"
	"github.com/marketsphere/backend/internal/middleware"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/utils"
)

type Handlers struct {
	Health   *handlers.HealthHandler
	Auth     *handlers.AuthHandler
	Category *handlers.CategoryHandler
	Product  *handlers.ProductHandler
	Wishlist *handlers.WishlistHandler
	Order    *handlers.OrderHandler
	Admin    *handlers.AdminHandler
}

func SetupRouter(cfg *config.Config, jwtManager *utils.JWTManager, h Handlers) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS(cfg.CORSAllowedOrigins))

	r.GET("/health", h.Health.Check)
	r.GET("/docs/openapi.yaml", serveOpenAPISpec)

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", h.Auth.Register)
			auth.POST("/login", h.Auth.Login)
			auth.GET("/me", middleware.AuthRequired(jwtManager), h.Auth.Me)
		}

		api.GET("/categories", h.Category.List)

		products := api.Group("/products")
		{
			products.GET("", h.Product.List)
			products.GET("/:id", h.Product.GetByID)
			products.POST("", middleware.AuthRequired(jwtManager), h.Product.Create)
			products.PUT("/:id", middleware.AuthRequired(jwtManager), h.Product.Update)
			products.DELETE("/:id", middleware.AuthRequired(jwtManager), h.Product.Delete)
		}

		if h.Wishlist != nil {
			wishlist := api.Group("/wishlist", middleware.AuthRequired(jwtManager))
			{
				wishlist.GET("", h.Wishlist.List)
				wishlist.POST("/:productId", h.Wishlist.Add)
				wishlist.DELETE("/:productId", h.Wishlist.Remove)
			}
		}

		if h.Order != nil {
			orders := api.Group("/orders", middleware.AuthRequired(jwtManager))
			{
				orders.POST("", h.Order.Create)
				orders.GET("/purchases", h.Order.ListPurchases)
				orders.GET("/sales", h.Order.ListSales)
			}
		}

		if h.Admin != nil {
			admin := api.Group("/admin",
				middleware.AuthRequired(jwtManager),
				middleware.RequireRoles(models.RoleAdmin),
			)
			{
				admin.GET("/stats", h.Admin.GetStats)
				admin.GET("/products", h.Admin.ListProducts)
				admin.PATCH("/products/:id/status", h.Admin.UpdateProductStatus)
			}
		}
	}

	return r
}

func serveOpenAPISpec(c *gin.Context) {
	candidates := []string{
		filepath.Join("docs", "openapi.yaml"),
		filepath.Join("backend", "docs", "openapi.yaml"),
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			c.File(p)
			return
		}
	}
	utils.JSONError(c, utils.NewAppError(http.StatusNotFound, "OpenAPI specification not found"))
}
