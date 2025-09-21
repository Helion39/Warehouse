package model

import (
	"time"

	"gorm.io/gorm"
)

// Merchant represents the merchants table
type Merchant struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name" gorm:"type:varchar(255);not null"`
	Address   string         `json:"address" gorm:"type:text;not null"`
	Photo     string         `json:"photo" gorm:"type:varchar(500)"`
	Phone     string         `json:"phone" gorm:"type:varchar(20);not null"`
	KeeperID  uint           `json:"keeper_id" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relations
	MerchantProducts []MerchantProduct `json:"merchant_products,omitempty" gorm:"foreignKey:MerchantID"`
}

// TableName specifies the table name for Merchant
func (Merchant) TableName() string {
	return "merchants"
}
