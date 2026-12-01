package services

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/utils"
)

type WishlistService interface {
	List(ctx context.Context, userID uuid.UUID) ([]models.Wishlist, error)
	Add(ctx context.Context, userID, productID uuid.UUID) (*models.Wishlist, error)
	Remove(ctx context.Context, userID, productID uuid.UUID) error
}

type wishlistService struct {
	wishlistRepo repositories.WishlistRepository
	productRepo  repositories.ProductRepository
}

func NewWishlistService(wishlistRepo repositories.WishlistRepository, productRepo repositories.ProductRepository) WishlistService {
	return &wishlistService{
		wishlistRepo: wishlistRepo,
		productRepo:  productRepo,
	}
}

func (s *wishlistService) List(ctx context.Context, userID uuid.UUID) ([]models.Wishlist, error) {
	return s.wishlistRepo.ListByUserID(ctx, userID)
}

func (s *wishlistService) Add(ctx context.Context, userID, productID uuid.UUID) (*models.Wishlist, error) {
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, utils.NewAppError(http.StatusNotFound, "product not found")
	}
	if product.Status != models.StatusActive {
		return nil, utils.NewAppError(http.StatusBadRequest, "only active products can be added to wishlist")
	}

	existing, err := s.wishlistRepo.FindByUserAndProduct(ctx, userID, productID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, utils.NewAppError(http.StatusConflict, "product is already in your wishlist")
	}

	item := &models.Wishlist{
		UserID:    userID,
		ProductID: productID,
	}
	if err := s.wishlistRepo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *wishlistService) Remove(ctx context.Context, userID, productID uuid.UUID) error {
	rows, err := s.wishlistRepo.DeleteByUserAndProduct(ctx, userID, productID)
	if err != nil {
		return err
	}
	if rows == 0 {
		return utils.NewAppError(http.StatusNotFound, "wishlist entry not found")
	}
	return nil
}
