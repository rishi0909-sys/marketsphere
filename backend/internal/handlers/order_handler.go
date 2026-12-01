package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/marketsphere/backend/internal/middleware"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
)

type OrderHandler struct {
	orderService services.OrderService
}

func NewOrderHandler(orderService services.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) Create(c *gin.Context) {
	buyerID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	var input services.CreateOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid request payload"))
		return
	}

	order, err := h.orderService.CreateOrder(c.Request.Context(), buyerID, input)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, order)
}

func (h *OrderHandler) ListPurchases(c *gin.Context) {
	buyerID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	orders, err := h.orderService.ListPurchases(c.Request.Context(), buyerID)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, orders)
}

func (h *OrderHandler) ListSales(c *gin.Context) {
	sellerID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	orders, err := h.orderService.ListSales(c.Request.Context(), sellerID)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, orders)
}
