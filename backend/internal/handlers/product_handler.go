package handlers

import (
	"strconv"

	"mini-storefront/backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
)

// ProductHandler handles product HTTP requests
type ProductHandler struct {
	productRepo *repositories.ProductRepository
}

// NewProductHandler creates a new product handler
func NewProductHandler(productRepo *repositories.ProductRepository) *ProductHandler {
	return &ProductHandler{productRepo: productRepo}
}

// GetAll returns all products with optional filtering and pagination
// GET /products?category_id=1&page=1&page_size=20
func (h *ProductHandler) GetAll(c *fiber.Ctx) error {
	params := repositories.FindAllParams{
		Page:     1,
		PageSize: 20,
	}

	// Parse category_id filter
	if categoryIDStr := c.Query("category_id"); categoryIDStr != "" {
		categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid category_id")
		}
		id := uint(categoryID)
		params.CategoryID = &id
	}

	// Parse pagination
	if pageStr := c.Query("page"); pageStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid page number")
		}
		params.Page = page
	}

	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		pageSize, err := strconv.Atoi(pageSizeStr)
		if err != nil || pageSize < 1 || pageSize > 100 {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid page_size (1-100)")
		}
		params.PageSize = pageSize
	}

	products, total, err := h.productRepo.FindAll(params)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to fetch products")
	}

	// Calculate pagination info
	totalPages := int(total) / params.PageSize
	if int(total)%params.PageSize > 0 {
		totalPages++
	}

	return c.JSON(fiber.Map{
		"data":        products,
		"page":        params.Page,
		"page_size":   params.PageSize,
		"total":       total,
		"total_pages": totalPages,
	})
}

// GetByID returns a product by ID
// GET /products/:id
func (h *ProductHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid product ID")
	}

	product, err := h.productRepo.FindByID(uint(id))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "Product not found")
	}

	return c.JSON(product)
}
