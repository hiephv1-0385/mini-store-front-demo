package handlers

import (
	"strconv"

	"mini-storefront/backend/internal/middleware"
	"mini-storefront/backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

// OrderHandler handles order HTTP requests
type OrderHandler struct {
	orderService *services.OrderService
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService *services.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// CreateOrder creates a new order from the user's cart
// POST /orders
func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	var req services.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
	}

	order, err := h.orderService.CreateOrder(userID, req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(order)
}

// GetOrderByID retrieves an order by ID
// GET /orders/:id
func (h *OrderHandler) GetOrderByID(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	orderID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid order ID")
	}

	order, err := h.orderService.GetOrderByID(uint(orderID))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Order not found")
	}

	// Verify order belongs to user
	if order.UserID != userID {
		return fiber.NewError(fiber.StatusForbidden, "Access denied")
	}

	return c.JSON(order)
}

// GetOrderByNumber retrieves an order by order number
// GET /orders/by-number/:orderNumber
func (h *OrderHandler) GetOrderByNumber(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	orderNumber := c.Params("orderNumber")
	if orderNumber == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Order number is required")
	}

	order, err := h.orderService.GetOrderByNumber(orderNumber)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Order not found")
	}

	// Verify order belongs to user
	if order.UserID != userID {
		return fiber.NewError(fiber.StatusForbidden, "Access denied")
	}

	return c.JSON(order)
}

// GetUserOrders retrieves all orders for the authenticated user
// GET /orders
func (h *OrderHandler) GetUserOrders(c *fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	orders, err := h.orderService.GetUserOrders(userID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to retrieve orders")
	}

	return c.JSON(orders)
}
