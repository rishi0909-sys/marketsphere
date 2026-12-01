package services

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/repositories"
	"github.com/marketsphere/backend/internal/utils"
	"github.com/shopspring/decimal"
)

type CreateProductInput struct {
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Price       string                  `json:"price"`
	CategoryID  string                  `json:"category_id"`
	ImageURL    string                  `json:"image_url"`
	Condition   models.ProductCondition `json:"condition"`
}

type UpdateProductInput struct {
	Title       *string                  `json:"title"`
	Description *string                  `json:"description"`
	Price       *string                  `json:"price"`
	CategoryID  *string                  `json:"category_id"`
	ImageURL    *string                  `json:"image_url"`
	Condition   *models.ProductCondition `json:"condition"`
	Status      *models.ProductStatus    `json:"status"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

type ProductService interface {
	CreateProduct(sellerID uuid.UUID, input CreateProductInput) (*models.Product, error)
	GetProduct(id uuid.UUID) (*models.Product, error)
	ListActiveProducts(filter repositories.ProductFilter) ([]models.Product, PaginationMeta, error)
	UpdateProduct(id uuid.UUID, actorID uuid.UUID, input UpdateProductInput) (*models.Product, error)
	DeleteProduct(id uuid.UUID, actorID uuid.UUID) error
}

type productService struct {
	productRepo  repositories.ProductRepository
	categoryRepo repositories.CategoryRepository
}

func NewProductService(productRepo repositories.ProductRepository, categoryRepo repositories.CategoryRepository) ProductService {
	return &productService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *productService) CreateProduct(sellerID uuid.UUID, input CreateProductInput) (*models.Product, error) {
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)
	imageURL := strings.TrimSpace(input.ImageURL)

	if len(title) < 3 || len(title) > 200 {
		return nil, utils.NewAppError(http.StatusBadRequest, "title must be between 3 and 200 characters")
	}
	if len(description) < 10 {
		return nil, utils.NewAppError(http.StatusBadRequest, "description must be at least 10 characters")
	}

	price, err := decimal.NewFromString(strings.TrimSpace(input.Price))
	if err != nil || !price.GreaterThan(decimal.Zero) {
		return nil, utils.NewAppError(http.StatusBadRequest, "price must be a positive decimal number")
	}

	categoryID, err := uuid.Parse(strings.TrimSpace(input.CategoryID))
	if err != nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "invalid category_id")
	}
	category, err := s.categoryRepo.FindByID(categoryID)
	if err != nil {
		return nil, err
	}
	if category == nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "category not found")
	}

	if err := validateImageURL(imageURL); err != nil {
		return nil, err
	}

	if !input.Condition.IsValid() {
		return nil, utils.NewAppError(http.StatusBadRequest, "condition must be one of NEW, LIKE_NEW, GOOD, FAIR")
	}

	product := &models.Product{
		SellerID:    sellerID,
		CategoryID:  categoryID,
		Title:       title,
		Description: description,
		Price:       price.Round(2),
		ImageURL:    imageURL,
		Condition:   input.Condition,
		Status:      models.StatusActive,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) GetProduct(id uuid.UUID) (*models.Product, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, utils.NewAppError(http.StatusNotFound, "product not found")
	}
	return product, nil
}

func (s *productService) ListActiveProducts(filter repositories.ProductFilter) ([]models.Product, PaginationMeta, error) {
	activeStatus := models.StatusActive
	filter.Status = &activeStatus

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

func (s *productService) UpdateProduct(id uuid.UUID, actorID uuid.UUID, input UpdateProductInput) (*models.Product, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, utils.NewAppError(http.StatusNotFound, "product not found")
	}
	if product.SellerID != actorID {
		return nil, utils.NewAppError(http.StatusForbidden, "you can only edit your own listings")
	}
	if product.Status == models.StatusSold {
		return nil, utils.NewAppError(http.StatusBadRequest, "sold products cannot be edited")
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if len(title) < 3 || len(title) > 200 {
			return nil, utils.NewAppError(http.StatusBadRequest, "title must be between 3 and 200 characters")
		}
		product.Title = title
	}
	if input.Description != nil {
		desc := strings.TrimSpace(*input.Description)
		if len(desc) < 10 {
			return nil, utils.NewAppError(http.StatusBadRequest, "description must be at least 10 characters")
		}
		product.Description = desc
	}
	if input.Price != nil {
		price, err := decimal.NewFromString(strings.TrimSpace(*input.Price))
		if err != nil || !price.GreaterThan(decimal.Zero) {
			return nil, utils.NewAppError(http.StatusBadRequest, "price must be a positive decimal number")
		}
		product.Price = price.Round(2)
	}
	if input.CategoryID != nil {
		catID, err := uuid.Parse(strings.TrimSpace(*input.CategoryID))
		if err != nil {
			return nil, utils.NewAppError(http.StatusBadRequest, "invalid category_id")
		}
		cat, err := s.categoryRepo.FindByID(catID)
		if err != nil {
			return nil, err
		}
		if cat == nil {
			return nil, utils.NewAppError(http.StatusBadRequest, "category not found")
		}
		product.CategoryID = catID
	}
	if input.ImageURL != nil {
		imgURL := strings.TrimSpace(*input.ImageURL)
		if err := validateImageURL(imgURL); err != nil {
			return nil, err
		}
		product.ImageURL = imgURL
	}
	if input.Condition != nil {
		if !input.Condition.IsValid() {
			return nil, utils.NewAppError(http.StatusBadRequest, "condition must be one of NEW, LIKE_NEW, GOOD, FAIR")
		}
		product.Condition = *input.Condition
	}
	if input.Status != nil {
		if *input.Status != models.StatusActive && *input.Status != models.StatusArchived {
			return nil, utils.NewAppError(http.StatusBadRequest, "sellers may only set status to ACTIVE or ARCHIVED")
		}
		product.Status = *input.Status
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}
	return product, nil
}

func (s *productService) DeleteProduct(id uuid.UUID, actorID uuid.UUID) error {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return err
	}
	if product == nil {
		return utils.NewAppError(http.StatusNotFound, "product not found")
	}
	if product.SellerID != actorID {
		return utils.NewAppError(http.StatusForbidden, "you can only delete your own listings")
	}
	if product.Status == models.StatusSold {
		return utils.NewAppError(http.StatusBadRequest, "sold products cannot be deleted")
	}
	return s.productRepo.Delete(id)
}

func validateImageURL(raw string) error {
	if raw == "" {
		return utils.NewAppError(http.StatusBadRequest, "image_url is required")
	}
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return utils.NewAppError(http.StatusBadRequest, "image_url must be a valid http or https URL")
	}
	return nil
}
