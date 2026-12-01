package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
)

type AdminHandler struct {
	adminService services.AdminService
}

func NewAdminHandler(adminService services.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) GetStats(c *gin.Context) {
	stats, err := h.adminService.GetStats(c.Request.Context())
	if err != nil {
		utils.JSONError(c, err)
		return
	}
	utils.JSONSuccess(c, http.StatusOK, stats)
}

func (h *AdminHandler) ListProducts(c *gin.Context) {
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

	if statusStr := strings.TrimSpace(c.Query("status")); statusStr != "" {
		st := models.ProductStatus(strings.ToUpper(statusStr))
		if !st.IsValid() {
			utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid status filter"))
			return
		}
		filter.Status = &st
	}

	products, meta, err := h.adminService.ListProducts(filter)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccessWithMeta(c, http.StatusOK, products, meta)
}

func (h *AdminHandler) UpdateProductStatus(c *gin.Context) {
	productID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid product id"))
		return
	}

	var input services.UpdateProductStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid request payload"))
		return
	}

	product, err := h.adminService.UpdateProductStatus(productID, input.Status)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, product)
}
