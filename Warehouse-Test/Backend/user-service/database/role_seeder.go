package database

import (
	"log"
	"warehouse-project-go/user-service/model"

	"gorm.io/gorm"
)

func SeedRole(db *gorm.DB) {
	roles := []model.Role{
		{
			Name: "Manager",
		},
		{
			Name: "Keeper",
		},
	}

	for _, role := range roles {
		if err := db.FirstOrCreate(&role, model.Role{Name: role.Name}).Error; err != nil {
			log.Fatalf("%s: %v", err.Error(), err)
		} else {
			log.Printf("Role %s created", role.Name)
		}
	}
}
