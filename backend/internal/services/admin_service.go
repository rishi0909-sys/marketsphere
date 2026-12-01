package services

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/utils"
)

type AdminStats struct {
	TotalUsers          int64 `json:"total_users"`
	TotalActiveProducts int64 `json:"total_active_products"`
	TotalSoldProducts   int64 `json:"total_sold_products"`
	TotalOrders         int64 `json:"total_orders"`
}

type UpdateProductStatusInput struct {
	Status models.ProductStatus `json:"status"`
}

type AdminService interface {
	GetStats(ctx context.Context) (*AdminStats, error)
	ListProducts(filter repositories.ProductFilter) ([]models.Product, PaginationMeta, error)
	UpdateProductStatus(productID uuid.UUID, status models.ProductStatus) (*models.Product, error)
}

type adminService struct {
	userRepo    repositories.UserRepository
	productRepo repositories.ProductRepository
	orderRepo   repositories.OrderRepository
}

func NewAdminService(
	userRepo repositories.UserRepository,
	productRepo repositories.ProductRepository,
	orderRepo repositories.OrderRepository,
) AdminService {
	return &adminService{
		userRepo:    userRepo,
		productRepo: productRepo,
		orderRepo:   orderRepo,
	}
}

func (s *adminService) GetStats(ctx context.Context) (*AdminStats, error) {
	totalUsers, err := s.userRepo.Count()
	if err != nil {
		return nil, err
	}
	activeProducts, err := s.productRepo.CountByStatus(models.StatusActive)
	if err != nil {
		return nil, err
	}
	soldProducts, err := s.productRepo.CountByStatus(models.StatusSold)
	if err != nil {
		return nil, err
	}
	totalOrders, err := s.orderRepo.Count(ctx)
	if err != nil {
		return nil, err
	}

	return &AdminStats{
		TotalUsers:          totalUsers,
		TotalActiveProducts: activeProducts,
		TotalSoldProducts:   soldProducts,
		TotalOrders:         totalOrders,
	}, nil
}

func (s *adminService) ListProducts(filter repositories.ProductFilter) ([]models.Product, PaginationMeta, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 20
	}

	products, total, err := s.productRepo.List(filter)
	if err != nil {
		return nil, PaginationMeta{}, err
	}

	totalPages := (total + int64(filter.Limit) - 1) / int64(filter.Limit)
	if totalPages == 0 {
		totalPages = 1
	}

	return products, PaginationMeta{
		Page:       filter.Page,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *adminService) UpdateProductStatus(productID uuid.UUID, newStatus models.ProductStatus) (*models.Product, error) {
	if !newStatus.IsValid() {
		return nil, utils.NewAppError(http.StatusBadRequest, "status must be one of ACTIVE, SOLD, ARCHIVED")
	}

	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, utils.NewAppError(http.StatusNotFound, "product not found")
	}

	// Validate allowed admin status transitions:
	// - SOLD products cannot be reopened to ACTIVE.
	// - Admins cannot mark a product as SOLD directly (orders control SOLD).
	if newStatus == models.StatusSold && product.Status != models.StatusSold {
		return nil, utils.NewAppError(http.StatusBadRequest, "products can only become SOLD through a completed order")
	}
	if product.Status == models.StatusSold && newStatus == models.StatusActive {
		return nil, utils.NewAppError(http.StatusBadRequest, "sold products cannot be reactivated")
	}

	product.Status = newStatus
	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}
	return product, nil
}
