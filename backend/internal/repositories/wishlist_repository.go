package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"gorm.io/gorm"
)

type WishlistRepository interface {
	ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.Wishlist, error)
	FindByUserAndProduct(ctx context.Context, userID, productID uuid.UUID) (*models.Wishlist, error)
	Create(ctx context.Context, item *models.Wishlist) error
	DeleteByUserAndProduct(ctx context.Context, userID, productID uuid.UUID) (int64, error)
}

type wishlistRepository struct {
	db *gorm.DB
}

func NewWishlistRepository(db *gorm.DB) WishlistRepository {
	return &wishlistRepository{db: db}
}

func (r *wishlistRepository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]models.Wishlist, error) {
	var items []models.Wishlist
	err := r.db.WithContext(ctx).
		Preload("Product").
		Preload("Product.Category").
		Preload("Product.Seller").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *wishlistRepository) FindByUserAndProduct(ctx context.Context, userID, productID uuid.UUID) (*models.Wishlist, error) {
	var item models.Wishlist
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND product_id = ?", userID, productID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *wishlistRepository) Create(ctx context.Context, item *models.Wishlist) error {
	if err := r.db.WithContext(ctx).Create(item).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).
		Preload("Product").
		Preload("Product.Category").
		Preload("Product.Seller").
		First(item, "id = ?", item.ID).Error
}

func (r *wishlistRepository) DeleteByUserAndProduct(ctx context.Context, userID, productID uuid.UUID) (int64, error) {
	res := r.db.WithContext(ctx).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&models.Wishlist{})
	return res.RowsAffected, res.Error
}
