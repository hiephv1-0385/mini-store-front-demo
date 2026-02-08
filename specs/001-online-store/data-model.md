# Data Model: Mini Storefront - Online Store

**Feature**: 001-online-store  
**Created**: 2026-02-08  
**Status**: Complete

## Overview

This document defines the data entities, relationships, validation rules, and state transitions for the Mini Storefront e-commerce system. All entities are implemented in both backend (Go/GORM models) and frontend (TypeScript interfaces).

## Entity Relationship Diagram

```
┌─────────────┐       ┌─────────────┐
│    User     │       │  Category   │       ┌─────────────┐
├─────────────┤       ├─────────────┤       │   Product   │
│ id (PK)     │       │ id (PK)     │       ├─────────────┤
│ email       │       │ name        │◄──────┤ id (PK)     │
│ password    │       │ description │  1:N  │ name        │
│ name        │       │ display_ord │       │ description │
│ created_at  │       │ created_at  │       │ price       │
│ last_login  │       │ updated_at  │       │ category_id │
└──────┬──────┘       └─────────────┘       │ created_at  │
       │                                     │ updated_at  │
       │ 1:N                                 └──────┬──────┘
       │                                            │
       │                                            │ 1:N
       │                                            │
       │              ┌─────────────┐       ┌──────▼──────┐
       │              │    Order    │       │  OrderItem  │
       │              ├─────────────┤       ├─────────────┤
       └──────────────►│ id (PK)     │◄──────┤ id (PK)     │
                      │ order_num   │  1:N  │ order_id    │
                      │ user_id (FK)│       │ product_id  │
                      │ cust_name   │       │ product_name│
                      │ cust_email  │       │ price       │
                      │ ship_addr   │       │ quantity    │
                      │ total_amt   │       │ line_total  │
                      │ pay_status  │       │ created_at  │
                      │ created_at  │       └─────────────┘
                      └─────────────┘

Note: Cart and CartItem are now backend entities (per-user persistence),
      replacing the previous frontend-only localStorage approach
```

## Entities

### User

**Purpose**: Represents a registered customer account for authentication and order tracking

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `email` (string, 200 chars): User's email address, unique, used for login
- `password` (string, 255 chars): Bcrypt hashed password (stores hash, not plaintext)
- `name` (string, 200 chars, nullable): User's full name (optional at registration)
- `created_at` (timestamp): Account creation time
- `last_login_at` (timestamp, nullable): Last successful login timestamp

**Validation Rules**:
- `email`: Required, valid email format, max 200 characters, unique across all users
- `password`: Required (hashed), minimum 8 characters before hashing
- `name`: Optional, max 200 characters
- `last_login_at`: Auto-updated on successful login

**Relationships**:
- Has many `Order` (one-to-many)
- Has one `Cart` (one-to-one, if implementing backend cart persistence)

**Indexes**:
- Primary key on `id`
- Unique index on `email` (for login lookups)
- Index on `created_at` for user statistics

**Security**:
- Password must be hashed using bcrypt (cost factor 10-12)
- Never return password hash in API responses
- Email treated as case-insensitive (normalize to lowercase)

**Sample Data**:
```json
{
  "id": 1,
  "email": "john.doe@example.com",
  "password": "$2a$12$KIXxLVqGfY8H7V3zN6W8/.vN9QqP7d2gZ9x4K5y6Z8D5H7j8K9l0m",
  "name": "John Doe",
  "created_at": "2026-02-08T10:00:00Z",
  "last_login_at": "2026-02-08T14:30:00Z"
}
```

---

### Category

**Purpose**: Organizes products into logical groupings for easier browsing

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `name` (string, 100 chars): Display name (e.g., "Electronics", "Clothing")
- `description` (text, nullable): Brief description of category contents
- `display_order` (integer, default 0): Sorting order for display (lower = higher priority)
- `created_at` (timestamp): Record creation time
- `updated_at` (timestamp): Last modification time

**Validation Rules**:
- `name`: Required, max 100 characters, unique
- `description`: Optional, max 500 characters
- `display_order`: Non-negative integer

**Relationships**:
- Has many `Product` (one-to-many)

**Indexes**:
- Primary key on `id`
- Unique index on `name`
- Index on `display_order` for sorting

**Sample Data**:
```json
{
  "id": 1,
  "name": "Electronics",
  "description": "Electronic devices and accessories",
  "display_order": 1,
  "created_at": "2026-02-08T10:00:00Z",
  "updated_at": "2026-02-08T10:00:00Z"
}
```

---

### Product

**Purpose**: Represents items available for purchase in the storefront

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `name` (string, 200 chars): Product display name
- `description` (text): Detailed product description (markdown supported)
- `price` (decimal(10,2)): Price in USD, non-negative
- `category_id` (integer, FK): Reference to Category
- `created_at` (timestamp): Record creation time
- `updated_at` (timestamp): Last modification time

**Validation Rules**:
- `name`: Required, max 200 characters
- `description`: Required, max 2000 characters
- `price`: Required, non-negative, max 2 decimal places
- `category_id`: Required, must reference existing Category

**Relationships**:
- Belongs to `Category` (many-to-one)
- Has many `OrderItem` (one-to-many)

**Indexes**:
- Primary key on `id`
- Foreign key index on `category_id`
- Composite index on `(category_id, created_at)` for category listings

**Business Rules**:
- Products are pre-populated (no runtime creation)
- All products are always available (no inventory tracking)
- Price changes require database migration (fixed data)

**Sample Data**:
```json
{
  "id": 101,
  "name": "Wireless Mouse",
  "description": "Ergonomic wireless mouse with 2.4GHz connection, 1600 DPI, 6 buttons, and long battery life",
  "price": 29.99,
  "category_id": 1,
  "created_at": "2026-02-08T10:00:00Z",
  "updated_at": "2026-02-08T10:00:00Z"
}
```

---

### Order

**Purpose**: Represents a completed purchase transaction

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `order_number` (string, 20 chars): Human-readable order identifier (e.g., "ORD-20260208-0001")
- `user_id` (integer, FK): Reference to User who placed the order
- `customer_name` (string, 200 chars): Customer's full name (from checkout form or user profile)
- `customer_email` (string, 200 chars): Customer's email address (from user account)
- `shipping_address` (text): Full shipping address (multiline)
- `total_amount` (decimal(10,2)): Order total in USD
- `payment_status` (string, 20 chars): "SIMULATED_SUCCESS" or "SIMULATED_FAILED"
- `created_at` (timestamp): Order creation time (order date)

**Validation Rules**:
- `order_number`: Required, unique, format "ORD-YYYYMMDD-####"
- `user_id`: Required, must reference existing User
- `customer_name`: Required, 2-200 characters
- `customer_email`: Required, valid email format, max 200 characters
- `shipping_address`: Required, max 500 characters
- `total_amount`: Required, positive, matches sum of order items
- `payment_status`: Required, enum ["SIMULATED_SUCCESS", "SIMULATED_FAILED"]

**Relationships**:
- Belongs to `User` (many-to-one)
- Has many `OrderItem` (one-to-many, cascade delete)

**Indexes**:
- Primary key on `id`
- Unique index on `order_number`
- Foreign key index on `user_id`
- Index on `customer_email` for customer lookup
- Index on `created_at` for order history queries

**State Transitions**:
```
[User Authenticated] → [Cart Complete] → [Checkout Form Submitted] → [Order Created]
                                                                      ↓
                                                           payment_status = "SIMULATED_SUCCESS"
```

**Business Rules**:
- Order number generated on creation using format: `ORD-{YYYYMMDD}-{sequence}`
- User ID must reference authenticated user who placed the order
- Total amount must equal sum of all order item line totals
- Orders are immutable after creation (no updates/cancellations)
- Payment status always "SIMULATED_SUCCESS" (no real payment)

**Sample Data**:
```json
{
  "id": 5001,
  "order_number": "ORD-20260208-0001",
  "user_id": 1,
  "customer_name": "John Doe",
  "customer_email": "john.doe@example.com",
  "shipping_address": "123 Main St\nApt 4B\nNew York, NY 10001",
  "total_amount": 59.97,
  "payment_status": "SIMULATED_SUCCESS",
  "created_at": "2026-02-08T14:32:15Z"
}
```

---

### OrderItem

**Purpose**: Links products to orders with purchase details at time of order

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `order_id` (integer, FK): Reference to Order
- `product_id` (integer, FK): Reference to Product
- `product_name` (string, 200 chars): Product name snapshot (for historical accuracy)
- `price` (decimal(10,2)): Product price at time of purchase (snapshot)
- `quantity` (integer): Number of items purchased (1-999)
- `line_total` (decimal(10,2)): Calculated as `price * quantity`
- `created_at` (timestamp): Record creation time

**Validation Rules**:
- `order_id`: Required, must reference existing Order
- `product_id`: Required, must reference existing Product
- `product_name`: Required, max 200 characters
- `price`: Required, positive
- `quantity`: Required, range 1-999
- `line_total`: Required, must equal `price * quantity`

**Relationships**:
- Belongs to `Order` (many-to-one)
- References `Product` (many-to-one, no foreign key constraint for historical data)

**Indexes**:
- Primary key on `id`
- Foreign key index on `order_id`
- Index on `product_id` for product purchase history

**Business Rules**:
- Captures product snapshot (name, price) at time of purchase
- `product_id` preserved even if product later deleted from catalog
- Line total calculated on order creation: `line_total = price * quantity`
- Immutable after creation

**Sample Data**:
```json
{
  "id": 10001,
  "order_id": 5001,
  "product_id": 101,
  "product_name": "Wireless Mouse",
  "price": 29.99,
  "quantity": 2,
  "line_total": 59.98,
  "created_at": "2026-02-08T14:32:15Z"
}
```

---

### Cart (Backend Entity - Per User)

**Purpose**: Persistent collection of products per authenticated user before checkout

**Storage**: Backend database (linked to user_id)

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `user_id` (integer, FK): Reference to User who owns the cart
- `updated_at` (timestamp): Last modification time

**Validation Rules**:
- `user_id`: Required, must reference existing User, unique (one cart per user)
- `updated_at`: Auto-updated on any cart modification

**Relationships**:
- Belongs to `User` (many-to-one, but enforced as one-to-one)
- Has many `CartItem` (one-to-many, cascade delete)

**Indexes**:
- Primary key on `id`
- Unique index on `user_id` (ensures one cart per user)

**Business Rules**:
- One cart per user (automatically created on first add-to-cart)
- Cart persists indefinitely until checkout or manual clearing
- Cart is server-side (no localStorage dependency)
- Cart validated during checkout (verify products still exist and prices match)
- Cart cleared after successful order creation

**State Transitions**:
```
[User Logs In] → [Cart Loaded/Created] → [Add/Modify Items] → [Has Items]
                                                               ↓
                                                        [Checkout] → [Order Created] → [Cart Cleared]
                                                               ↓
                                                        [Clear Cart] → [Empty]
```

**Sample Data**:
```json
{
  "id": 101,
  "user_id": 1,
  "updated_at": "2026-02-08T14:25:30.123Z",
  "items": [
    {
      "id": 1001,
      "cart_id": 101,
      "product_id": 101,
      "product_name": "Wireless Mouse",
      "price": 29.99,
      "quantity": 2,
      "line_total": 59.98
    }
  ]
}
```

---

### CartItem (Backend Entity)

**Purpose**: Links products to user carts with quantities

**Attributes**:
- `id` (integer, PK): Unique identifier, auto-increment
- `cart_id` (integer, FK): Reference to Cart
- `product_id` (integer, FK): Reference to Product
- `product_name` (string, 200 chars): Product name snapshot
- `price` (decimal(10,2)): Product price snapshot
- `quantity` (integer): Number of items (1-999)
- `line_total` (decimal(10,2)): Calculated as `price * quantity`
- `created_at` (timestamp): When item was added to cart

**Validation Rules**:
- `cart_id`: Required, must reference existing Cart
- `product_id`: Required, must reference existing Product
- `product_name`: Required, max 200 characters
- `price`: Required, positive
- `quantity`: Required, range 1-999
- `line_total`: Required, must equal `price * quantity`

**Relationships**:
- Belongs to `Cart` (many-to-one)
- References `Product` (many-to-one)

**Indexes**:
- Primary key on `id`
- Foreign key index on `cart_id`
- Unique composite index on `(cart_id, product_id)` (one product per cart)

**Business Rules**:
- Unique product per cart (quantity updated if product already exists)
- Product snapshot (name, price) captured on add-to-cart
- Line total calculated automatically: `line_total = price * quantity`
- Mutable until checkout (can update quantity or delete)

---

## Database Schema (SQL)

### SQLite Schema Definition

```sql
-- Users table
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email VARCHAR(200) NOT NULL UNIQUE COLLATE NOCASE,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(200),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    last_login_at DATETIME
);

CREATE UNIQUE INDEX idx_users_email ON users(LOWER(email));
CREATE INDEX idx_users_created_at ON users(created_at);

-- Categories table
CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    display_order INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_categories_display_order ON categories(display_order);

-- Products table
CREATE TABLE products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK(price >= 0),
    category_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (category_id) REFERENCES categories(id)
);

CREATE INDEX idx_products_category_id ON products(category_id);
CREATE INDEX idx_products_category_created ON products(category_id, created_at);

-- Orders table
CREATE TABLE orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    order_number VARCHAR(20) NOT NULL UNIQUE,
    user_id INTEGER NOT NULL,
    customer_name VARCHAR(200) NOT NULL,
    customer_email VARCHAR(200) NOT NULL,
    shipping_address TEXT NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL CHECK(total_amount > 0),
    payment_status VARCHAR(20) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE UNIQUE INDEX idx_orders_order_number ON orders(order_number);
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_orders_customer_email ON orders(customer_email);
CREATE INDEX idx_orders_created_at ON orders(created_at);

-- Order items table
CREATE TABLE order_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    product_name VARCHAR(200) NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK(price > 0),
    quantity INTEGER NOT NULL CHECK(quantity > 0 AND quantity < 1000),
    line_total DECIMAL(10, 2) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
);

CREATE INDEX idx_order_items_order_id ON order_items(order_id);
CREATE INDEX idx_order_items_product_id ON order_items(product_id);

-- Carts table
CREATE TABLE carts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL UNIQUE,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_carts_user_id ON carts(user_id);

-- Cart items table
CREATE TABLE cart_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cart_id INTEGER NOT NULL,
    product_id INTEGER NOT NULL,
    product_name VARCHAR(200) NOT NULL,
    price DECIMAL(10, 2) NOT NULL CHECK(price > 0),
    quantity INTEGER NOT NULL CHECK(quantity > 0 AND quantity < 1000),
    line_total DECIMAL(10, 2) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (cart_id) REFERENCES carts(id) ON DELETE CASCADE,
    FOREIGN KEY (product_id) REFERENCES products(id),
    UNIQUE(cart_id, product_id)
);

CREATE INDEX idx_cart_items_cart_id ON cart_items(cart_id);
CREATE INDEX idx_cart_items_product_id ON cart_items(product_id);
CREATE UNIQUE INDEX idx_cart_items_cart_product ON cart_items(cart_id, product_id);

-- Triggers for updated_at timestamps
CREATE TRIGGER update_categories_timestamp 
    AFTER UPDATE ON categories
BEGIN
    UPDATE categories SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER update_products_timestamp 
    AFTER UPDATE ON products
BEGIN
    UPDATE products SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE TRIGGER update_carts_timestamp 
    AFTER UPDATE ON carts
BEGIN
    UPDATE carts SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;
```

## Go/GORM Models

```go
package models

import (
    "time"
    "gorm.io/gorm"
)

type User struct {
    ID          uint       `gorm:"primaryKey" json:"id"`
    Email       string     `gorm:"size:200;not null;uniqueIndex:idx_users_email" json:"email"`
    Password    string     `gorm:"size:255;not null" json:"-"` // Never serialize password
    Name        string     `gorm:"size:200" json:"name,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    LastLoginAt *time.Time `json:"last_login_at,omitempty"`
    Orders      []Order    `gorm:"foreignKey:UserID" json:"orders,omitempty"`
    Cart        *Cart      `gorm:"foreignKey:UserID" json:"cart,omitempty"`
}

type Category struct {
    ID           uint      `gorm:"primaryKey" json:"id"`
    Name         string    `gorm:"size:100;not null;unique" json:"name"`
    Description  string    `gorm:"type:text" json:"description"`
    DisplayOrder int       `gorm:"default:0" json:"display_order"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
    Products     []Product `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

type Product struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    Name        string    `gorm:"size:200;not null" json:"name"`
    Description string    `gorm:"type:text;not null" json:"description"`
    Price       float64   `gorm:"type:decimal(10,2);not null;check:price >= 0" json:"price"`
    CategoryID  uint      `gorm:"not null;index" json:"category_id"`
    Category    Category  `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type Order struct {
    ID              uint        `gorm:"primaryKey" json:"id"`
    OrderNumber     string      `gorm:"size:20;not null;uniqueIndex" json:"order_number"`
    UserID          uint        `gorm:"not null;index" json:"user_id"`
    User            User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
    CustomerName    string      `gorm:"size:200;not null" json:"customer_name"`
    CustomerEmail   string      `gorm:"size:200;not null;index" json:"customer_email"`
    ShippingAddress string      `gorm:"type:text;not null" json:"shipping_address"`
    TotalAmount     float64     `gorm:"type:decimal(10,2);not null;check:total_amount > 0" json:"total_amount"`
    PaymentStatus   string      `gorm:"size:20;not null" json:"payment_status"`
    CreatedAt       time.Time   `json:"created_at"`
    Items           []OrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
}

type OrderItem struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    OrderID     uint      `gorm:"not null;index" json:"order_id"`
    ProductID   uint      `gorm:"not null;index" json:"product_id"`
    ProductName string    `gorm:"size:200;not null" json:"product_name"`
    Price       float64   `gorm:"type:decimal(10,2);not null;check:price > 0" json:"price"`
    Quantity    int       `gorm:"not null;check:quantity > 0 AND quantity < 1000" json:"quantity"`
    LineTotal   float64   `gorm:"type:decimal(10,2);not null" json:"line_total"`
    CreatedAt   time.Time `json:"created_at"`
}

type Cart struct {
    ID        uint       `gorm:"primaryKey" json:"id"`
    UserID    uint       `gorm:"not null;uniqueIndex" json:"user_id"`
    User      User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
    UpdatedAt time.Time  `json:"updated_at"`
    Items     []CartItem `gorm:"foreignKey:CartID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
}

type CartItem struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    CartID      uint      `gorm:"not null;index;uniqueIndex:idx_cart_product" json:"cart_id"`
    ProductID   uint      `gorm:"not null;index;uniqueIndex:idx_cart_product" json:"product_id"`
    ProductName string    `gorm:"size:200;not null" json:"product_name"`
    Price       float64   `gorm:"type:decimal(10,2);not null;check:price > 0" json:"price"`
    Quantity    int       `gorm:"not null;check:quantity > 0 AND quantity < 1000" json:"quantity"`
    LineTotal   float64   `gorm:"type:decimal(10,2);not null" json:"line_total"`
    CreatedAt   time.Time `json:"created_at"`
}
```

## TypeScript Interfaces (Frontend)

```typescript
// types/models.ts

export interface User {
  id: number;
  email: string;
  name?: string;
  created_at: string;
  last_login_at?: string;
}

export interface Category {
  id: number;
  name: string;
  description?: string;
  display_order: number;
  created_at: string;
  updated_at: string;
}

export interface Product {
  id: number;
  name: string;
  description: string;
  price: number;
  category_id: number;
  category?: Category;
  created_at: string;
  updated_at: string;
}

export interface Order {
  id: number;
  order_number: string;
  user_id: number;
  customer_name: string;
  customer_email: string;
  shipping_address: string;
  total_amount: number;
  payment_status: 'SIMULATED_SUCCESS' | 'SIMULATED_FAILED';
  created_at: string;
  items?: OrderItem[];
  user?: User;
}

export interface OrderItem {
  id: number;
  order_id: number;
  product_id: number;
  product_name: string;
  price: number;
  quantity: number;
  line_total: number;
  created_at: string;
}

export interface CartItem {
  id: number;
  cart_id: number;
  product_id: number;
  product_name: string;
  price: number;
  quantity: number;
  line_total: number;
  created_at: string;
}

export interface Cart {
  id: number;
  user_id: number;
  updated_at: string;
  items: CartItem[];
}

// Auth-related interfaces
export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  name?: string;
}

export interface AuthResponse {
  user: User;
  token: string;
  expires_at: string;
}
```

## Data Migration & Seeding

### Migration Files

```
backend/migrations/
├── 001_create_users.sql
├── 002_create_categories.sql
├── 003_create_products.sql
├── 004_create_carts.sql
├── 005_create_cart_items.sql
├── 006_create_orders.sql
├── 007_create_order_items.sql
└── 008_seed_data.sql
```

### Sample Seed Data

See [research.md](research.md#migration-strategy) for complete seed data examples.

## Summary

All entities documented with:
- ✅ Complete attribute definitions (7 entities: User, Category, Product, Order, OrderItem, Cart, CartItem)
- ✅ Validation rules specified
- ✅ Relationships mapped (including User authentication flow)
- ✅ Indexes planned for performance
- ✅ Business rules documented
- ✅ Sample data provided
- ✅ SQL schema defined (with authentication tables)
- ✅ Go/GORM models specified (with password hashing)
- ✅ TypeScript interfaces defined (including auth types)

**Authentication Features**:
- User registration with email/password (no verification)
- Secure password hashing (bcrypt)
- Session-based authentication
- Per-user cart persistence
- User-linked order history

Ready for Phase 1 Contract Generation with authentication endpoints.
