package repositories

import (
	"mini-storefront/backend/internal/models"

	"gorm.io/gorm"
)

// CategoryRepository handles category data access operations
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository creates a new category repository
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// FindAll retrieves all categories ordered by display_order
func (r *CategoryRepository) FindAll() ([]models.Category, error) {
	var categories []models.Category
	err := r.db.Order("display_order ASC, name ASC").Find(&categories).Error
	return categories, err
}

// FindByID retrieves a category by ID with optional products
func (r *CategoryRepository) FindByID(id uint, includeProducts bool) (*models.Category, error) {
	var category models.Category
	query := r.db

	if includeProducts {
		query = query.Preload("Products")
	}

	err := query.First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}
