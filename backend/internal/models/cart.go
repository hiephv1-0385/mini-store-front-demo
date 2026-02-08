package models

import "time"

// Cart represents a user's shopping cart (backend persistence)
type Cart struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"uniqueIndex;not null" json:"user_id"`
	UpdatedAt time.Time  `gorm:"not null" json:"updated_at"`
	Items     []CartItem `gorm:"foreignKey:CartID" json:"items,omitempty"`
}

// TableName specifies the table name for Cart
func (Cart) TableName() string {
	return "carts"
}

// CartItem represents an item in a user's shopping cart
type CartItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CartID      uint      `gorm:"not null;index;uniqueIndex:idx_cart_product" json:"cart_id"`
	ProductID   uint      `gorm:"not null;uniqueIndex:idx_cart_product" json:"product_id"`
	ProductName string    `gorm:"size:200;not null" json:"product_name"`
	Price       float64   `gorm:"type:decimal(10,2);not null;check:price > 0" json:"price"`
	Quantity    int       `gorm:"not null;check:quantity >= 1 AND quantity <= 999" json:"quantity"`
	LineTotal   float64   `gorm:"type:decimal(10,2);not null;check:line_total > 0" json:"line_total"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
}

// TableName specifies the table name for CartItem
func (CartItem) TableName() string {
	return "cart_items"
}
