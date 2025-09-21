package model

import (
	"time"

	"gorm.io/gorm"
)

// MerchantProduct represents the merchant_products table
type MerchantProduct struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	MerchantID  uint           `json:"merchant_id" gorm:"not null;index"`
	ProductID   uint           `json:"product_id" gorm:"not null;index"`
	Stock       int            `json:"stock" gorm:"not null;default:0"`
	WarehouseID uint           `json:"warehouse_id" gorm:"not null;index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relations
	Merchant Merchant `json:"merchant,omitempty" gorm:"foreignKey:MerchantID"`
}

// TableName specifies the table name for MerchantProduct
func (MerchantProduct) TableName() string {
	return "merchant_products"
}
