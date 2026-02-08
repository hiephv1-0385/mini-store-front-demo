package handlers

import (
	"strconv"

	"mini-storefront/backend/internal/middleware"
	"mini-storefront/backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

// CartHandler handles cart HTTP requests
type CartHandler struct {
	cartService *services.CartService
}

// NewCartHandler creates a new cart handler
func NewCartHandler(cartService *services.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

// GetCart returns the user's cart
// GET /cart
func (h *CartHandler) GetCart(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	cart, err := h.cartService.GetOrCreateCart(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get cart")
	}

	summary := h.cartService.CalculateTotals(cart)

	return c.JSON(fiber.Map{
		"cart":    cart,
		"summary": summary,
	})
}

// AddItemRequest represents the request to add an item to cart
type AddItemRequest struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

// AddItem adds a product to the cart
// POST /cart/items
func (h *CartHandler) AddItem(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	var req AddItemRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.ProductID == 0 || req.Quantity <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product_id or quantity")
	}

	err = h.cartService.AddToCart(userID, req.ProductID, req.Quantity)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Get updated cart
	cart, err := h.cartService.GetCart(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get cart")
	}

	summary := h.cartService.CalculateTotals(cart)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Item added to cart",
		"cart":    cart,
		"summary": summary,
	})
}

// UpdateItemRequest represents the request to update cart item quantity
type UpdateItemRequest struct {
	Quantity int `json:"quantity"`
}

// UpdateItem updates the quantity of a cart item
// PUT /cart/items/:id
func (h *CartHandler) UpdateItem(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	itemID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid item ID")
	}

	var req UpdateItemRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	if req.Quantity <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Quantity must be positive")
	}

	err = h.cartService.UpdateQuantity(userID, uint(itemID), req.Quantity)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Get updated cart
	cart, err := h.cartService.GetCart(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get cart")
	}

	summary := h.cartService.CalculateTotals(cart)

	return c.JSON(fiber.Map{
		"message": "Cart updated",
		"cart":    cart,
		"summary": summary,
	})
}

// RemoveItem removes an item from the cart
// DELETE /cart/items/:id
func (h *CartHandler) RemoveItem(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	itemID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid item ID")
	}

	err = h.cartService.RemoveFromCart(userID, uint(itemID))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Get updated cart
	cart, err := h.cartService.GetCart(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to get cart")
	}

	summary := h.cartService.CalculateTotals(cart)

	return c.JSON(fiber.Map{
		"message": "Item removed from cart",
		"cart":    cart,
		"summary": summary,
	})
}

// ClearCart removes all items from the cart
// DELETE /cart
func (h *CartHandler) ClearCart(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	err = h.cartService.ClearCart(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to clear cart")
	}

	return c.JSON(fiber.Map{
		"message": "Cart cleared",
	})
}
