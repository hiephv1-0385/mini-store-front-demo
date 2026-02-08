package main

import (
	"fmt"
	"log"

	"mini-storefront/backend/internal/config"
	"mini-storefront/backend/internal/handlers"
	"mini-storefront/backend/internal/middleware"
	"mini-storefront/backend/internal/repositories"
	"mini-storefront/backend/internal/services"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Setup database
	db, err := config.SetupDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to setup database: %v", err)
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName:      "Mini Storefront API",
		ErrorHandler: defaultErrorHandler,
	})

	// Global middleware
	app.Use(middleware.Logger())
	app.Use(middleware.CORS(cfg.CORSOrigin))

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"env":    cfg.Env,
		})
	})

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	productRepo := repositories.NewProductRepository(db)
	cartRepo := repositories.NewCartRepository(db)
	orderRepo := repositories.NewOrderRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	cartService := services.NewCartService(cartRepo, productRepo)
	orderService := services.NewOrderService(orderRepo, cartRepo, productRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	categoryHandler := handlers.NewCategoryHandler(categoryRepo)
	productHandler := handlers.NewProductHandler(productRepo)
	cartHandler := handlers.NewCartHandler(cartService)
	orderHandler := handlers.NewOrderHandler(orderService)

	// API routes
	api := app.Group("/api/v1")

	// Auth routes (public)
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", authHandler.Logout)

	// Protected auth routes
	authMiddleware := middleware.Auth(middleware.AuthConfig{JWTSecret: cfg.JWTSecret})
	auth.Get("/me", authMiddleware, authHandler.GetCurrentUser)

	// Product routes (protected)
	products := api.Group("/products", authMiddleware)
	products.Get("/", productHandler.GetAll)
	products.Get("/:id", productHandler.GetByID)

	// Category routes (protected)
	categories := api.Group("/categories", authMiddleware)
	categories.Get("/", categoryHandler.GetAll)
	categories.Get("/:id", categoryHandler.GetByID)

	// Cart routes (protected)
	cart := api.Group("/cart", authMiddleware)
	cart.Get("/", cartHandler.GetCart)
	cart.Post("/items", cartHandler.AddItem)
	cart.Put("/items/:id", cartHandler.UpdateItem)
	cart.Delete("/items/:id", cartHandler.RemoveItem)
	cart.Delete("/", cartHandler.ClearCart)

	// Order routes (protected)
	orders := api.Group("/orders", authMiddleware)
	orders.Post("/", orderHandler.CreateOrder)
	orders.Get("/", orderHandler.GetUserOrders)
	orders.Get("/by-number/:orderNumber", orderHandler.GetOrderByNumber)
	orders.Get("/:id", orderHandler.GetOrderByID)

	// Start server
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Starting server on %s (env: %s)", addr, cfg.Env)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// defaultErrorHandler handles errors globally
func defaultErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}
