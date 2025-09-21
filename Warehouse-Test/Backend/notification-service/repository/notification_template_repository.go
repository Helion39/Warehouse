package repository

import (
	"context"
	"warehouse-project-go/notification-service/model"

	"gorm.io/gorm"
)

// NotificationTemplateRepositoryInterface defines the contract for notification template repository
type NotificationTemplateRepositoryInterface interface {
	Create(ctx context.Context, template *model.NotificationTemplate) error
	GetByID(ctx context.Context, id uint) (*model.NotificationTemplate, error)
	GetByName(ctx context.Context, name string) (*model.NotificationTemplate, error)
	GetByType(ctx context.Context, templateType string) ([]*model.NotificationTemplate, error)
	GetAll(ctx context.Context, limit int, offset int) ([]*model.NotificationTemplate, error)
	GetActive(ctx context.Context) ([]*model.NotificationTemplate, error)
	Update(ctx context.Context, template *model.NotificationTemplate) error
	Delete(ctx context.Context, id uint) error
	Activate(ctx context.Context, id uint) error
	Deactivate(ctx context.Context, id uint) error
}

// NotificationTemplateRepository implements NotificationTemplateRepositoryInterface
type NotificationTemplateRepository struct {
	db *gorm.DB
}

// NewNotificationTemplateRepository creates a new notification template repository
func NewNotificationTemplateRepository(db *gorm.DB) NotificationTemplateRepositoryInterface {
	return &NotificationTemplateRepository{
		db: db,
	}
}

// Create creates a new notification template
func (r *NotificationTemplateRepository) Create(ctx context.Context, template *model.NotificationTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

// GetByID retrieves a notification template by ID
func (r *NotificationTemplateRepository) GetByID(ctx context.Context, id uint) (*model.NotificationTemplate, error) {
	var template model.NotificationTemplate
	err := r.db.WithContext(ctx).First(&template, id).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// GetByName retrieves a notification template by name
func (r *NotificationTemplateRepository) GetByName(ctx context.Context, name string) (*model.NotificationTemplate, error) {
	var template model.NotificationTemplate
	err := r.db.WithContext(ctx).
		Where("name = ? AND is_active = ?", name, true).
		First(&template).Error
	if err != nil {
		return nil, err
	}
	return &template, nil
}

// GetByType retrieves notification templates by type
func (r *NotificationTemplateRepository) GetByType(ctx context.Context, templateType string) ([]*model.NotificationTemplate, error) {
	var templates []*model.NotificationTemplate
	err := r.db.WithContext(ctx).
		Where("type = ? AND is_active = ?", templateType, true).
		Order("name ASC").
		Find(&templates).Error
	return templates, err
}

// GetAll retrieves all notification templates with pagination
func (r *NotificationTemplateRepository) GetAll(ctx context.Context, limit int, offset int) ([]*model.NotificationTemplate, error) {
	var templates []*model.NotificationTemplate
	err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&templates).Error
	return templates, err
}

// GetActive retrieves all active notification templates
func (r *NotificationTemplateRepository) GetActive(ctx context.Context) ([]*model.NotificationTemplate, error) {
	var templates []*model.NotificationTemplate
	err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Order("name ASC").
		Find(&templates).Error
	return templates, err
}

// Update updates a notification template
func (r *NotificationTemplateRepository) Update(ctx context.Context, template *model.NotificationTemplate) error {
	return r.db.WithContext(ctx).Save(template).Error
}

// Delete soft deletes a notification template
func (r *NotificationTemplateRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.NotificationTemplate{}, id).Error
}

// Activate activates a notification template
func (r *NotificationTemplateRepository) Activate(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&model.NotificationTemplate{}).
		Where("id = ?", id).
		Update("is_active", true).Error
}

// Deactivate deactivates a notification template
func (r *NotificationTemplateRepository) Deactivate(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).
		Model(&model.NotificationTemplate{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}