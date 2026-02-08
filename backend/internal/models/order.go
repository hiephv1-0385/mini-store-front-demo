package models

import "time"

// Order represents a completed purchase transaction
type Order struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	OrderNumber     string      `gorm:"uniqueIndex;size:20;not null" json:"order_number"`
	UserID          uint        `gorm:"not null;index" json:"user_id"`
	CustomerName    string      `gorm:"size:200;not null" json:"customer_name"`
	CustomerEmail   string      `gorm:"size:200;not null;index" json:"customer_email"`
	ShippingAddress string      `gorm:"type:text;not null" json:"shipping_address"`
	TotalAmount     float64     `gorm:"type:decimal(10,2);not null;check:total_amount > 0" json:"total_amount"`
	PaymentStatus   string      `gorm:"size:20;not null;default:'SIMULATED_SUCCESS'" json:"payment_status"`
	CreatedAt       time.Time   `gorm:"not null;index" json:"created_at"`
	Items           []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

// TableName specifies the table name for Order
func (Order) TableName() string {
	return "orders"
}

// OrderItem represents a product within an order
type OrderItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OrderID     uint      `gorm:"not null;index" json:"order_id"`
	ProductID   uint      `gorm:"not null;index" json:"product_id"`
	ProductName string    `gorm:"size:200;not null" json:"product_name"`
	Price       float64   `gorm:"type:decimal(10,2);not null;check:price > 0" json:"price"`
	Quantity    int       `gorm:"not null;check:quantity >= 1 AND quantity <= 999" json:"quantity"`
	LineTotal   float64   `gorm:"type:decimal(10,2);not null;check:line_total > 0" json:"line_total"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
}

// TableName specifies the table name for OrderItem
func (OrderItem) TableName() string {
	return "order_items"
}
