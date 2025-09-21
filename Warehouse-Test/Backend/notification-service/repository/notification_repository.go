package repository

import (
	"context"
	"time"
	"warehouse-project-go/notification-service/model"

	"gorm.io/gorm"
)

// NotificationRepositoryInterface defines the contract for notification repository
type NotificationRepositoryInterface interface {
	Create(ctx context.Context, notification *model.Notification) error
	GetByID(ctx context.Context, id uint) (*model.Notification, error)
	GetByStatus(ctx context.Context, status string, limit int) ([]*model.Notification, error)
	GetByRecipient(ctx context.Context, recipient string, limit int, offset int) ([]*model.Notification, error)
	Update(ctx context.Context, notification *model.Notification) error
	Delete(ctx context.Context, id uint) error
	GetPendingNotifications(ctx context.Context, limit int) ([]*model.Notification, error)
	GetFailedNotifications(ctx context.Context, limit int) ([]*model.Notification, error)
	GetRetryableNotifications(ctx context.Context, limit int) ([]*model.Notification, error)
	MarkAsSent(ctx context.Context, id uint) error
	MarkAsFailed(ctx context.Context, id uint, errorMsg string) error
	GetStatistics(ctx context.Context, from, to time.Time) (map[string]int64, error)
}

// NotificationRepository implements NotificationRepositoryInterface
type NotificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *gorm.DB) NotificationRepositoryInterface {
	return &NotificationRepository{
		db: db,
	}
}

// Create creates a new notification
func (r *NotificationRepository) Create(ctx context.Context, notification *model.Notification) error {
	return r.db.WithContext(ctx).Create(notification).Error
}

// GetByID retrieves a notification by ID
func (r *NotificationRepository) GetByID(ctx context.Context, id uint) (*model.Notification, error) {
	var notification model.Notification
	err := r.db.WithContext(ctx).
		Preload("Template").
		First(&notification, id).Error
	if err != nil {
		return nil, err
	}
	return &notification, nil
}

// GetByStatus retrieves notifications by status
func (r *NotificationRepository) GetByStatus(ctx context.Context, status string, limit int) ([]*model.Notification, error) {
	var notifications []*model.Notification
	err := r.db.WithContext(ctx).
		Where("status = ?", status).
		Limit(limit).
		Order("created_at ASC").
		Find(&notifications).Error
	return notifications, err
}

// GetByRecipient retrieves notifications by recipient with pagination
func (r *NotificationRepository) GetByRecipient(ctx context.Context, recipient string, limit int, offset int) ([]*model.Notification, error) {
	var notifications []*model.Notification
	err := r.db.WithContext(ctx).
		Where("recipient = ?", recipient).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&notifications).Error
	return notifications, err
}

// Update updates a notification
func (r *NotificationRepository) Update(ctx context.Context, notification *model.Notification) error {
	return r.db.WithContext(ctx).Save(notification).Error
}

// Delete soft deletes a notification
func (r *NotificationRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Notification{}, id).Error
}

// GetPendingNotifications retrieves pending notifications
func (r *NotificationRepository) GetPendingNotifications(ctx context.Context, limit int) ([]*model.Notification, error) {
	return r.GetByStatus(ctx, model.NotificationStatusPending, limit)
}

// GetFailedNotifications retrieves failed notifications
func (r *NotificationRepository) GetFailedNotifications(ctx context.Context, limit int) ([]*model.Notification, error) {
	return r.GetByStatus(ctx, model.NotificationStatusFailed, limit)
}

// GetRetryableNotifications retrieves notifications that can be retried
func (r *NotificationRepository) GetRetryableNotifications(ctx context.Context, limit int) ([]*model.Notification, error) {
	var notifications []*model.Notification
	err := r.db.WithContext(ctx).
		Where("status = ? AND retry_count < max_retries", model.NotificationStatusFailed).
		Limit(limit).
		Order("created_at ASC").
		Find(&notifications).Error
	return notifications, err
}

// MarkAsSent marks a notification as sent
func (r *NotificationRepository) MarkAsSent(ctx context.Context, id uint) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":    model.NotificationStatusSent,
			"sent_at":   now,
			"error_msg": "",
		}).Error
}

// MarkAsFailed marks a notification as failed
func (r *NotificationRepository) MarkAsFailed(ctx context.Context, id uint, errorMsg string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      model.NotificationStatusFailed,
			"failed_at":   now,
			"error_msg":   errorMsg,
			"retry_count": gorm.Expr("retry_count + 1"),
		}).Error
}

// GetStatistics retrieves notification statistics for a date range
func (r *NotificationRepository) GetStatistics(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	stats := make(map[string]int64)

	// Count by status
	var statusCounts []struct {
		Status string
		Count  int64
	}

	err := r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Select("status, COUNT(*) as count").
		Where("created_at BETWEEN ? AND ?", from, to).
		Group("status").
		Scan(&statusCounts).Error

	if err != nil {
		return nil, err
	}

	for _, sc := range statusCounts {
		stats[sc.Status] = sc.Count
	}

	// Count by type
	var typeCounts []struct {
		Type  string
		Count int64
	}

	err = r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Select("type, COUNT(*) as count").
		Where("created_at BETWEEN ? AND ?", from, to).
		Group("type").
		Scan(&typeCounts).Error

	if err != nil {
		return nil, err
	}

	for _, tc := range typeCounts {
		stats[tc.Type+"_count"] = tc.Count
	}

	// Total count
	var totalCount int64
	err = r.db.WithContext(ctx).
		Model(&model.Notification{}).
		Where("created_at BETWEEN ? AND ?", from, to).
		Count(&totalCount).Error

	if err != nil {
		return nil, err
	}

	stats["total"] = totalCount

	return stats, nil
}