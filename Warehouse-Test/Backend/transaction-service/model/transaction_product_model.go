package model

import (
	"time"

	"gorm.io/gorm"
)

// TransactionProduct represents the transaction products table
type TransactionProduct struct {
	ID                   uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	ProductID            uint           `json:"product_id" gorm:"type:bigint;not null"`
	ProductName          string         `json:"product_name" gorm:"-"`  // Virtual field for response
	ProductPhoto         string         `json:"product_photo" gorm:"-"` // Virtual field for response
	ProductAbout         string         `json:"product_about" gorm:"-"` // Virtual field for response
	ProductCategoryID    uint           `json:"product_category_id" gorm:"-"`
	ProductCategoryName  string         `json:"product_category_name" gorm:"-"`
	ProductCategoryPhoto string         `json:"product_category_photo" gorm:"-"`
	Quantity             int64          `json:"quantity" gorm:"type:bigint;not null"`
	Price                int64          `json:"price" gorm:"type:bigint;not null"`
	SubTotal             int64          `json:"sub_total" gorm:"type:bigint;not null"`
	TransactionID        uint           `json:"transaction_id" gorm:"type:bigint;not null"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relationships
	Transaction *Transaction `json:"transaction,omitempty" gorm:"foreignKey:TransactionID;references:ID"`
}
