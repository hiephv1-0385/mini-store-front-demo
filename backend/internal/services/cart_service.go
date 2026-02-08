package services

import (
	"errors"
	"mini-storefront/backend/internal/models"
	"mini-storefront/backend/internal/repositories"
)

// CartService handles cart business logic
type CartService struct {
	cartRepo    *repositories.CartRepository
	productRepo *repositories.ProductRepository
}

// NewCartService creates a new cart service
func NewCartService(cartRepo *repositories.CartRepository, productRepo *repositories.ProductRepository) *CartService {
	return &CartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

// GetOrCreateCart retrieves user's cart or creates if it doesn't exist
func (s *CartService) GetOrCreateCart(userID uint) (*models.Cart, error) {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		// Cart doesn't exist, create new one
		return s.cartRepo.CreateCart(userID)
	}
	return cart, nil
}

// AddToCart adds a product to the cart
func (s *CartService) AddToCart(userID, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	// Get product to capture current price
	product, err := s.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	// Get or create cart
	cart, err := s.GetOrCreateCart(userID)
	if err != nil {
		return err
	}

	// Add item to cart with product details
	return s.cartRepo.AddItem(cart.ID, productID, quantity, product.Name, product.Price)
}

// UpdateQuantity updates the quantity of a cart item
func (s *CartService) UpdateQuantity(userID, itemID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	// Verify cart belongs to user
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return errors.New("cart not found")
	}

	// Verify item belongs to cart
	found := false
	for _, i := range cart.Items {
		if i.ID == itemID {
			found = true
			break
		}
	}

	if !found {
		return errors.New("cart item not found")
	}

	return s.cartRepo.UpdateItemQuantity(itemID, quantity)
}

// RemoveFromCart removes an item from the cart
func (s *CartService) RemoveFromCart(userID, itemID uint) error {
	// Verify cart belongs to user
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return errors.New("cart not found")
	}

	// Verify item belongs to cart
	found := false
	for _, i := range cart.Items {
		if i.ID == itemID {
			found = true
			break
		}
	}

	if !found {
		return errors.New("cart item not found")
	}

	return s.cartRepo.RemoveItem(itemID)
}

// GetCart retrieves the user's cart with items
func (s *CartService) GetCart(userID uint) (*models.Cart, error) {
	return s.cartRepo.FindByUserID(userID)
}

// ClearCart removes all items from the cart
func (s *CartService) ClearCart(userID uint) error {
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return errors.New("cart not found")
	}

	return s.cartRepo.ClearCart(cart.ID)
}

// CartSummary represents cart totals
type CartSummary struct {
	ItemCount int     `json:"item_count"`
	Subtotal  float64 `json:"subtotal"`
}

// CalculateTotals calculates cart summary
func (s *CartService) CalculateTotals(cart *models.Cart) CartSummary {
	summary := CartSummary{}

	for _, item := range cart.Items {
		summary.ItemCount += item.Quantity
		summary.Subtotal += item.LineTotal
	}

	return summary
}
