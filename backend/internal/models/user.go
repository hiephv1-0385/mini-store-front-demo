package models

import "time"

// User represents a registered customer account
type User struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Email       string     `gorm:"uniqueIndex;size:200;not null" json:"email"`
	Password    string     `gorm:"size:255;not null" json:"-"` // Never return password in JSON
	Name        *string    `gorm:"size:200" json:"name,omitempty"`
	CreatedAt   time.Time  `gorm:"not null" json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

// TableName specifies the table name for User
func (User) TableName() string {
	return "users"
}
