package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/middleware"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
)

type WishlistHandler struct {
	wishlistService services.WishlistService
}

func NewWishlistHandler(wishlistService services.WishlistService) *WishlistHandler {
	return &WishlistHandler{wishlistService: wishlistService}
}

func (h *WishlistHandler) List(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	items, err := h.wishlistService.List(c.Request.Context(), userID)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, items)
}

func (h *WishlistHandler) Add(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	productID, err := uuid.Parse(c.Param("productId"))
	if err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid product id"))
		return
	}

	item, err := h.wishlistService.Add(c.Request.Context(), userID, productID)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, item)
}

func (h *WishlistHandler) Remove(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	productID, err := uuid.Parse(c.Param("productId"))
	if err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid product id"))
		return
	}

	if err := h.wishlistService.Remove(c.Request.Context(), userID, productID); err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, gin.H{"removed": true})
}
