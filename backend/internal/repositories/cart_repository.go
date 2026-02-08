package repositories

import (
	"mini-storefront/backend/internal/models"

	"gorm.io/gorm"
)

// CartRepository handles cart data access operations
type CartRepository struct {
	db *gorm.DB
}

// NewCartRepository creates a new cart repository
func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// FindByUserID retrieves a cart by user ID with items
func (r *CartRepository) FindByUserID(userID uint) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.Preload("Items").First(&cart, "user_id = ?", userID).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}

// CreateCart creates a new cart for a user
func (r *CartRepository) CreateCart(userID uint) (*models.Cart, error) {
	cart := &models.Cart{
		UserID: userID,
	}
	err := r.db.Create(cart).Error
	if err != nil {
		return nil, err
	}
	return cart, nil
}

// AddItem adds a product to the cart or updates quantity if it exists
func (r *CartRepository) AddItem(cartID, productID uint, quantity int, productName string, price float64) error {
	// Check if item already exists
	var existingItem models.CartItem
	err := r.db.First(&existingItem, "cart_id = ? AND product_id = ?", cartID, productID).Error

	if err == gorm.ErrRecordNotFound {
		// Create new item
		item := &models.CartItem{
			CartID:      cartID,
			ProductID:   productID,
			ProductName: productName,
			Price:       price,
			Quantity:    quantity,
			LineTotal:   price * float64(quantity),
		}
		return r.db.Create(item).Error
	}

	if err != nil {
		return err
	}

	// Update existing item quantity
	existingItem.Quantity += quantity
	existingItem.LineTotal = existingItem.Price * float64(existingItem.Quantity)
	return r.db.Save(&existingItem).Error
}

// UpdateItemQuantity updates the quantity of a cart item
func (r *CartRepository) UpdateItemQuantity(itemID uint, quantity int) error {
	var item models.CartItem
	if err := r.db.First(&item, itemID).Error; err != nil {
		return err
	}
	item.Quantity = quantity
	item.LineTotal = item.Price * float64(quantity)
	return r.db.Save(&item).Error
}

// RemoveItem removes a specific item from the cart
func (r *CartRepository) RemoveItem(itemID uint) error {
	return r.db.Delete(&models.CartItem{}, itemID).Error
}

// ClearCart removes all items from a cart
func (r *CartRepository) ClearCart(cartID uint) error {
	return r.db.Where("cart_id = ?", cartID).Delete(&models.CartItem{}).Error
}

// GetCartWithItems retrieves a cart with all its items
func (r *CartRepository) GetCartWithItems(cartID uint) (*models.Cart, error) {
	var cart models.Cart
	err := r.db.Preload("Items").First(&cart, cartID).Error
	if err != nil {
		return nil, err
	}
	return &cart, nil
}
