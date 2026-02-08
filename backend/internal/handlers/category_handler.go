package handlers

import (
	"strconv"

	"mini-storefront/backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
)

// CategoryHandler handles category HTTP requests
type CategoryHandler struct {
	categoryRepo *repositories.CategoryRepository
}

// NewCategoryHandler creates a new category handler
func NewCategoryHandler(categoryRepo *repositories.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{categoryRepo: categoryRepo}
}

// GetAll returns all categories
// GET /categories
func (h *CategoryHandler) GetAll(c *fiber.Ctx) error {
	categories, err := h.categoryRepo.FindAll()
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch categories")
	}

	return c.JSON(categories)
}

// GetByID returns a category by ID with optional products
// GET /categories/:id?include_products=true
func (h *CategoryHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid category ID")
	}

	// Check if products should be included
	includeProducts := c.Query("include_products") == "true"

	category, err := h.categoryRepo.FindByID(uint(id), includeProducts)
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Category not found")
	}

	return c.JSON(category)
}
