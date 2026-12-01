package repositories

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepository interface {
	PurchaseProduct(ctx context.Context, buyerID, productID uuid.UUID) (*models.Order, error)
	ListByBuyerID(ctx context.Context, buyerID uuid.UUID) ([]models.Order, error)
	ListBySellerID(ctx context.Context, sellerID uuid.UUID) ([]models.Order, error)
	Count(ctx context.Context) (int64, error)
}

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// PurchaseProduct executes the purchase atomically inside a PostgreSQL transaction
// using SELECT ... FOR UPDATE on the target product row to prevent double-selling
// under concurrent purchase attempts.
func (r *orderRepository) PurchaseProduct(ctx context.Context, buyerID, productID uuid.UUID) (*models.Order, error) {
	var createdOrder models.Order

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var product models.Product
		// Lock the product row for the duration of this transaction so concurrent
		// buyers serialize on the database row rather than racing in application memory.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", productID).
			First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return utils.NewAppError(http.StatusNotFound, "product not found")
			}
			return err
		}

		if product.SellerID == buyerID {
			return utils.NewAppError(http.StatusBadRequest, "you cannot purchase your own listing")
		}

		if product.Status != models.StatusActive {
			return utils.NewAppError(http.StatusConflict, "product is no longer available for purchase")
		}

		if err := tx.Model(&product).Update("status", models.StatusSold).Error; err != nil {
			return err
		}

		createdOrder = models.Order{
			BuyerID:   buyerID,
			SellerID:  product.SellerID,
			ProductID: product.ID,
			Amount:    product.Price,
			Status:    models.OrderStatusCompleted,
		}
		if err := tx.Create(&createdOrder).Error; err != nil {
			return err
		}

		return tx.Preload("Product").
			Preload("Product.Category").
			Preload("Buyer").
			Preload("Seller").
			First(&createdOrder, "id = ?", createdOrder.ID).Error
	})
	if err != nil {
		return nil, err
	}

	return &createdOrder, nil
}

func (r *orderRepository) ListByBuyerID(ctx context.Context, buyerID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.WithContext(ctx).
		Preload("Product").
		Preload("Product.Category").
		Preload("Seller").
		Where("buyer_id = ?", buyerID).
		Order("created_at DESC").
		Find(&orders).Error
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *orderRepository) ListBySellerID(ctx context.Context, sellerID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	err := r.db.WithContext(ctx).
		Preload("Product").
		Preload("Product.Category").
		Preload("Buyer").
		Where("seller_id = ?", sellerID).
		Order("created_at DESC").
		Find(&orders).Error
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *orderRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Order{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
