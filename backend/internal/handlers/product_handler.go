package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/middleware"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
	"github.com/shopspring/decimal"
)

type ProductHandler struct {
	productService services.ProductService
}

func NewProductHandler(productService services.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) List(c *gin.Context) {
	filter := repositories.ProductFilter{
		Search: strings.TrimSpace(c.Query("search")),
		Sort:   strings.TrimSpace(c.DefaultQuery("sort", "newest")),
		Page:   1,
		Limit:  20,
	}

	if pageStr := c.Query("page"); pageStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid page parameter"))
			return
		}
		filter.Page = page
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 100 {
			utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "limit must be between 1 and 100"))
			return
		}
		filter.Limit = limit
	}

	if catStr := strings.TrimSpace(c.Query("category_id")); catStr != "" {
		catID, err := uuid.Parse(catStr)
		if err != nil {
			utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid category_id"))
			return
		}
		filter.CategoryID = &catID
	}

	if minStr := strings.TrimSpace(c.Query("min_price")); minStr != "" {
		minPrice, err := decimal.NewFromString(minStr)
		if err != nil || minPrice.IsNegative() {
			utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid min_price"))
			return
		}
		filter.MinPrice = &minPrice
	}

	if maxStr := strings.TrimSpace(c.Query("max_price")); maxStr != "" {
		maxPrice, err := decimal.NewFromString(maxStr)
		if err != nil || maxPrice.IsNegative() {
			utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid max_price"))
			return
		}
		filter.MaxPrice = &maxPrice
	}

	products, meta, err := h.productService.ListActiveProducts(filter)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccessWithMeta(c, http.StatusOK, products, meta)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid product id"))
		return
	}

	product, err := h.productService.GetProduct(id)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, product)
}

func (h *ProductHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	var input services.CreateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid request payload"))
		return
	}

	product, err := h.productService.CreateProduct(userID, input)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid product id"))
		return
	}

	var input services.UpdateProductInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid request payload"))
		return
	}

	product, err := h.productService.UpdateProduct(id, userID, input)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid product id"))
		return
	}

	if err := h.productService.DeleteProduct(id, userID); err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, gin.H{"deleted": true})
}
