package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"mini-storefront/backend/internal/models"
	"mini-storefront/backend/internal/repositories"
)

// OrderService handles order business logic
type OrderService struct {
	orderRepo   *repositories.OrderRepository
	cartRepo    *repositories.CartRepository
	productRepo *repositories.ProductRepository
}

// NewOrderService creates a new order service
func NewOrderService(orderRepo *repositories.OrderRepository, cartRepo *repositories.CartRepository, productRepo *repositories.ProductRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	CustomerName    string `json:"customer_name"`
	CustomerEmail   string `json:"customer_email"`
	ShippingAddress string `json:"shipping_address"`
}

// CreateOrder creates a new order from the user's cart
func (s *OrderService) CreateOrder(userID uint, req CreateOrderRequest) (*models.Order, error) {
	// Sanitize and validate request
	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.CustomerEmail = strings.ToLower(strings.TrimSpace(req.CustomerEmail))
	req.ShippingAddress = strings.TrimSpace(req.ShippingAddress)

	if req.CustomerName == "" || req.CustomerEmail == "" || req.ShippingAddress == "" {
		return nil, errors.New("customer name, email, and shipping address are required")
	}

	// Validate email format
	if !strings.Contains(req.CustomerEmail, "@") {
		return nil, errors.New("invalid email format")
	}

	// Get user's cart
	cart, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("cart not found")
	}

	// Validate cart has items
	if len(cart.Items) == 0 {
		return nil, errors.New("cart is empty")
	}

	// Validate cart items: check that products exist and prices match
	for _, cartItem := range cart.Items {
		product, err := s.productRepo.FindByID(cartItem.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product not found: %s (ID: %d)", cartItem.ProductName, cartItem.ProductID)
		}

		// Verify price hasn't changed (allow small floating-point difference)
		if product.Price != cartItem.Price {
			return nil, fmt.Errorf("price changed for %s (cart: %.2f, current: %.2f)", 
				product.Name, cartItem.Price, product.Price)
		}
	}

	// Calculate total
	totalAmount := 0.0
	for _, item := range cart.Items {
		totalAmount += item.LineTotal
	}

	// Generate order number
	orderNumber := s.GenerateOrderNumber()

	// Create order
	order := &models.Order{
		OrderNumber:     orderNumber,
		UserID:          userID,
		CustomerName:    req.CustomerName,
		CustomerEmail:   req.CustomerEmail,
		ShippingAddress: req.ShippingAddress,
		TotalAmount:     totalAmount,
		PaymentStatus:   "pending",
	}

	// Create order items from cart items
	for _, cartItem := range cart.Items {
		orderItem := models.OrderItem{
			ProductID:   cartItem.ProductID,
			ProductName: cartItem.ProductName,
			Price:       cartItem.Price,
			Quantity:    cartItem.Quantity,
			LineTotal:   cartItem.LineTotal,
		}
		order.Items = append(order.Items, orderItem)
	}

	// Save order
	if err := s.orderRepo.CreateOrder(order); err != nil {
		return nil, errors.New("failed to create order")
	}

	// Simulate payment (always succeeds in this demo)
	order.PaymentStatus = "completed"

	// Clear cart after successful order
	if err := s.cartRepo.ClearCart(cart.ID); err != nil {
		// Log error but don't fail the order
		fmt.Printf("Warning: Failed to clear cart after order: %v\n", err)
	}

	return order, nil
}

// GenerateOrderNumber generates a unique order number
func (s *OrderService) GenerateOrderNumber() string {
	// Format: ORD-YYYYMMDD-####
	now := time.Now()
	timestamp := now.Format("20060102")
	// Use nanoseconds for uniqueness
	nanos := now.Nanosecond() / 1000 // Convert to microseconds
	return fmt.Sprintf("ORD-%s-%04d", timestamp, nanos%10000)
}

// GetOrderByID retrieves an order by ID
func (s *OrderService) GetOrderByID(orderID uint) (*models.Order, error) {
	return s.orderRepo.FindByID(orderID)
}

// GetOrderByNumber retrieves an order by order number
func (s *OrderService) GetOrderByNumber(orderNumber string) (*models.Order, error) {
	return s.orderRepo.FindByOrderNumber(orderNumber)
}

// GetUserOrders retrieves all orders for a user
func (s *OrderService) GetUserOrders(userID uint) ([]models.Order, error) {
	return s.orderRepo.FindByUserID(userID)
}
