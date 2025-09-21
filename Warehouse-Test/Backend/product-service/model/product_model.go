package model

import "time"

type Product struct {
	ID         uint     `gorm:"primaryKey" json:"id"`
	Name       string   `gorm:"type:varchar(255);not null" json:"name"`
	Barcode    string   `gorm:"type:varchar(255);unique;null" json:"barcode"`
	About      string   `gorm:"type:text" json:"about"`
	Thumbnail  string   `json:"thumbnail"`
	Price      float64  `gorm:"not null" json:"price"`
	IsPopular  bool     `gorm:"default:false" json:"is_popular"`
	CategoryID uint     `json:"category_id"`
	Category   Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
