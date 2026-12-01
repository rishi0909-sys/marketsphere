package services

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/utils"
)

type CreateOrderInput struct {
	ProductID string `json:"product_id"`
}

type OrderService interface {
	CreateOrder(ctx context.Context, buyerID uuid.UUID, input CreateOrderInput) (*models.Order, error)
	ListPurchases(ctx context.Context, buyerID uuid.UUID) ([]models.Order, error)
	ListSales(ctx context.Context, sellerID uuid.UUID) ([]models.Order, error)
}

type orderService struct {
	orderRepo repositories.OrderRepository
}

func NewOrderService(orderRepo repositories.OrderRepository) OrderService {
	return &orderService{orderRepo: orderRepo}
}

func (s *orderService) CreateOrder(ctx context.Context, buyerID uuid.UUID, input CreateOrderInput) (*models.Order, error) {
	productID, err := uuid.Parse(strings.TrimSpace(input.ProductID))
	if err != nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "invalid product_id")
	}

	return s.orderRepo.PurchaseProduct(ctx, buyerID, productID)
}

func (s *orderService) ListPurchases(ctx context.Context, buyerID uuid.UUID) ([]models.Order, error) {
	return s.orderRepo.ListByBuyerID(ctx, buyerID)
}

func (s *orderService) ListSales(ctx context.Context, sellerID uuid.UUID) ([]models.Order, error) {
	return s.orderRepo.ListBySellerID(ctx, sellerID)
}
