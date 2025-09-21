package database

import (
	"fmt"
	"warehouse-project-go/notification-service/configs"
	"warehouse-project-go/notification-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Postgres struct {
	DB *gorm.DB
}

func ConnectionPostgres(config configs.Config) (*Postgres, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		config.Psql.User,
		config.Psql.Password,
		config.Psql.Host,
		config.Psql.Port,
		config.Psql.DBName,
		config.Psql.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Errorf("[ConnectionPostgres-1] Failed to connect to database : %v", config.Psql.Host)
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Errorf("[ConnectionPostgres-2] Failed to get database connection")
		return nil, err
	}

	sqlDB.SetMaxOpenConns(config.Psql.DBMaxIdle)
	sqlDB.SetMaxIdleConns(config.Psql.DBMaxIdle)

	// Auto-migrate the models
	err = db.AutoMigrate(
		&model.NotificationTemplate{},
		&model.Notification{},
	)
	if err != nil {
		log.Errorf("[ConnectionPostgres-3] Failed to migrate database: %v", err)
		return nil, err
	}

	log.Info("[ConnectionPostgres] Database connected and migrated successfully")

	// Seed notification templates
	err = SeedNotificationTemplates(db)
	if err != nil {
		log.Errorf("[ConnectionPostgres-4] Failed to seed notification templates: %v", err)
		return nil, err
	}

	return &Postgres{DB: db}, nil
}
