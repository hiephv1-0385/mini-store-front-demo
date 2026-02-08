package repositories

import (
	"mini-storefront/backend/internal/models"

	"gorm.io/gorm"
)

// ProductRepository handles product data access operations
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// FindAllParams represents parameters for finding products
type FindAllParams struct {
	CategoryID *uint
	Page       int
	PageSize   int
}

// FindAll retrieves products with optional filtering and pagination
func (r *ProductRepository) FindAll(params FindAllParams) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{}).Preload("Category")

	// Apply category filter
	if params.CategoryID != nil {
		query = query.Where("category_id = ?", *params.CategoryID)
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if params.Page > 0 && params.PageSize > 0 {
		offset := (params.Page - 1) * params.PageSize
		query = query.Offset(offset).Limit(params.PageSize)
	}

	// Order by created_at DESC (newest first)
	query = query.Order("created_at DESC")

	err := query.Find(&products).Error
	return products, total, err
}

// FindByID retrieves a product by ID with category
func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.db.Preload("Category").First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// FindByCategoryID retrieves all products in a category
func (r *ProductRepository) FindByCategoryID(categoryID uint, page, pageSize int) ([]models.Product, int64, error) {
	return r.FindAll(FindAllParams{
		CategoryID: &categoryID,
		Page:       page,
		PageSize:   pageSize,
	})
}
