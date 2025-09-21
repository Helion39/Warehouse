package model

import (
	"time"

	"gorm.io/gorm"
)

// Warehouse adalah model untuk tabel warehouses
type Warehouse struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name" gorm:"type:varchar(255);not null"`
	Address   string         `json:"address" gorm:"type:text;not null"`
	Photo     string         `json:"photo" gorm:"type:varchar(500)"`
	Phone     string         `json:"phone" gorm:"type:varchar(20)"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relasi
	WarehouseProducts []WarehouseProduct `json:"warehouse_products,omitempty" gorm:"foreignKey:WarehouseID"`
}

// TableName mengembalikan nama tabel untuk model Warehouse
func (Warehouse) TableName() string {
	return "warehouses"
}
