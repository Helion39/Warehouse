package model

import (
	"time"

	"gorm.io/gorm"
)

// WarehouseProduct adalah model untuk tabel warehouse_products
type WarehouseProduct struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	WarehouseID uint           `json:"warehouse_id" gorm:"not null;index"`
	ProductID   uint           `json:"product_id" gorm:"not null;index"`
	Stock       int            `json:"stock" gorm:"not null;default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relasi
	Warehouse Warehouse `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseID"`
}

// TableName mengembalikan nama tabel untuk model WarehouseProduct
func (WarehouseProduct) TableName() string {
	return "warehouse_products"
}
