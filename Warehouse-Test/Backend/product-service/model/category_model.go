package model

import "time"

type Category struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Name      string     `gorm:"type:varchar(100);not null" json:"name"`
	Tagline   string     `gorm:"type:varchar(100);uniqueIndex" json:"tagline"`
	Photo     string     `gorm:"type:text" json:"photo"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	Products  []Product  `gorm:"foreignKey:CategoryID" json:"products"`
}
