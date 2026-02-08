package config

import (
	"fmt"
	"os"
	"path/filepath"

	"mini-storefront/backend/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SetupDatabase initializes the database connection and runs migrations
func SetupDatabase(cfg *Config) (*gorm.DB, error) {
	// Ensure the database directory exists
	dbDir := filepath.Dir(cfg.DBPath)
	if err := os.MkdirAll(dbDir, 0750); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Configure GORM logger
	logLevel := logger.Silent
	if cfg.Env == "development" {
		logLevel = logger.Info
	}

	// Open database connection
	db, err := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto-migrate models
	if err := AutoMigrate(db); err != nil {
		return nil, fmt.Errorf("failed to run auto-migration: %w", err)
	}

	// Seed initial data if database is empty
	if err := SeedData(db); err != nil {
		return nil, fmt.Errorf("failed to seed data: %w", err)
	}

	return db, nil
}

// AutoMigrate runs GORM auto-migration for all models
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
	)
}

// SeedData populates the database with initial data if tables are empty
func SeedData(db *gorm.DB) error {
	// Helper function for string pointers
	stringPtr := func(s string) *string {
		return &s
	}

	// Check if categories already exist
	var count int64
	if err := db.Model(&models.Category{}).Count(&count).Error; err != nil {
		return err
	}

	// Only seed if database is empty
	if count > 0 {
		return nil
	}

	// Seed categories
	categories := []models.Category{
		{Name: "Electronics", Description: stringPtr("Electronic devices and accessories"), ImageURL: "https://images.unsplash.com/photo-1498049794561-7780e7231661?w=400", DisplayOrder: 1},
		{Name: "Clothing", Description: stringPtr("Apparel and fashion items"), ImageURL: "https://images.unsplash.com/photo-1489987707025-afc232f7ea0f?w=400", DisplayOrder: 2},
		{Name: "Books", Description: stringPtr("Books and reading materials"), ImageURL: "https://images.unsplash.com/photo-1507842217343-583bb7270b66?w=400", DisplayOrder: 3},
		{Name: "Home & Kitchen", Description: stringPtr("Home appliances and kitchen essentials"), ImageURL: "https://images.unsplash.com/photo-1556911220-bff31c812dba?w=400", DisplayOrder: 4},
		{Name: "Sports & Outdoors", Description: stringPtr("Sports equipment and outdoor gear"), ImageURL: "https://images.unsplash.com/photo-1461896836934-ffe607ba8211?w=400", DisplayOrder: 5},
	}

	for _, category := range categories {
		if err := db.Create(&category).Error; err != nil {
			return fmt.Errorf("failed to seed category %s: %w", category.Name, err)
		}
	}

	// Seed products
	products := []models.Product{
		// Electronics (Category 1)
		{Name: "Wireless Mouse", Description: "Ergonomic wireless mouse with 2.4GHz connection, 1600 DPI, 6 buttons, and long battery life", Price: 29.99, ImageURL: "https://images.unsplash.com/photo-1527864550417-7fd91fc51a46?w=400", CategoryID: 1},
		{Name: "Mechanical Keyboard", Description: "RGB backlit mechanical keyboard with blue switches, perfect for gaming and typing", Price: 89.99, ImageURL: "https://images.unsplash.com/photo-1595225476474-87563907a212?w=400", CategoryID: 1},
		{Name: "USB-C Hub", Description: "7-in-1 USB-C hub with HDMI, USB 3.0, SD card reader, and PD charging", Price: 45.50, ImageURL: "https://images.unsplash.com/photo-1625948515291-69613efd103f?w=400", CategoryID: 1},
		{Name: "Wireless Headphones", Description: "Bluetooth 5.0 over-ear headphones with active noise cancellation and 30-hour battery", Price: 149.99, ImageURL: "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=400", CategoryID: 1},

		// Clothing (Category 2)
		{Name: "Cotton T-Shirt", Description: "100% cotton crew neck t-shirt, available in multiple colors", Price: 24.99, ImageURL: "https://images.unsplash.com/photo-1521572163474-6864f9cf17ab?w=400", CategoryID: 2},
		{Name: "Denim Jeans", Description: "Classic fit denim jeans with 5-pocket styling", Price: 59.99, ImageURL: "https://images.unsplash.com/photo-1542272604-787c3835535d?w=400", CategoryID: 2},
		{Name: "Hoodie", Description: "Comfortable fleece hoodie with kangaroo pocket", Price: 44.99, ImageURL: "https://images.unsplash.com/photo-1556821840-3a63f95609a7?w=400", CategoryID: 2},
		{Name: "Running Shoes", Description: "Lightweight running shoes with breathable mesh upper", Price: 79.99, ImageURL: "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=400", CategoryID: 2},

		// Books (Category 3)
		{Name: "JavaScript: The Good Parts", Description: "Essential guide to JavaScript best practices by Douglas Crockford", Price: 29.99, ImageURL: "https://images.unsplash.com/photo-1544947950-fa07a98d237f?w=400", CategoryID: 3},
		{Name: "Clean Code", Description: "A handbook of agile software craftsmanship by Robert C. Martin", Price: 39.99, ImageURL: "https://images.unsplash.com/photo-1532012197267-da84d127e765?w=400", CategoryID: 3},
		{Name: "Design Patterns", Description: "Elements of reusable object-oriented software", Price: 54.99, ImageURL: "https://images.unsplash.com/photo-1495446815901-a7297e633e8d?w=400", CategoryID: 3},
		{Name: "The Pragmatic Programmer", Description: "Your journey to mastery, 20th Anniversary Edition", Price: 44.99, ImageURL: "https://images.unsplash.com/photo-1512820790803-83ca734da794?w=400", CategoryID: 3},

		// Home & Kitchen (Category 4)
		{Name: "Coffee Maker", Description: "12-cup programmable coffee maker with auto-brew timer", Price: 79.99, ImageURL: "https://images.unsplash.com/photo-1517668808822-9ebb02f2a0e6?w=400", CategoryID: 4},
		{Name: "Blender", Description: "High-performance blender with 1000W motor and 6 speeds", Price: 99.99, ImageURL: "https://images.unsplash.com/photo-1585515320310-259814833e62?w=400", CategoryID: 4},
		{Name: "Non-Stick Cookware Set", Description: "10-piece non-stick cookware set with glass lids", Price: 129.99, ImageURL: "https://images.unsplash.com/photo-1584990347449-39f3a6c8e11c?w=400", CategoryID: 4},
		{Name: "Air Fryer", Description: "5.8-quart digital air fryer with 8 preset cooking functions", Price: 89.99, ImageURL: "https://images.unsplash.com/photo-1634460982485-026414551110?w=400", CategoryID: 4},

		// Sports & Outdoors (Category 5)
		{Name: "Yoga Mat", Description: "Premium eco-friendly yoga mat with carrying strap", Price: 34.99, ImageURL: "https://images.unsplash.com/photo-1601925260368-ae2f83cf8b7f?w=400", CategoryID: 5},
		{Name: "Dumbbell Set", Description: "Adjustable dumbbell set with 5-50 lbs weight range", Price: 199.99, ImageURL: "https://images.unsplash.com/photo-1534438327276-14e5300c3a48?w=400", CategoryID: 5},
		{Name: "Camping Tent", Description: "4-person waterproof camping tent with easy setup", Price: 149.99, ImageURL: "https://images.unsplash.com/photo-1478131143081-80f7f84ca84d?w=400", CategoryID: 5},
		{Name: "Bicycle Helmet", Description: "Lightweight bicycle helmet with adjustable fit and ventilation", Price: 49.99, ImageURL: "https://images.unsplash.com/photo-1557224023-03e90da9dbb4?w=400", CategoryID: 5},
	}

	for _, product := range products {
		if err := db.Create(&product).Error; err != nil {
			return fmt.Errorf("failed to seed product %s: %w", product.Name, err)
		}
	}

	return nil
}
