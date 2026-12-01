package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/marketsphere/backend/internal/middleware"
	"github.com/marketsphere/backend/internal/services"
	"github.com/marketsphere/backend/internal/utils"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input services.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid request payload"))
		return
	}

	res, err := h.authService.Register(input)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusCreated, res)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input services.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONError(c, utils.NewAppError(http.StatusBadRequest, "invalid request payload"))
		return
	}

	res, err := h.authService.Login(input)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, res)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "unauthorized"))
		return
	}

	user, err := h.authService.GetCurrentUser(userID)
	if err != nil {
		utils.JSONError(c, err)
		return
	}

	utils.JSONSuccess(c, http.StatusOK, user)
}
