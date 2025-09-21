package model

import (
	"time"

	"gorm.io/gorm"
)

// NotificationStatus represents the status of a notification
const (
	NotificationStatusPending = "pending"
	NotificationStatusSent    = "sent"
	NotificationStatusFailed  = "failed"
	NotificationStatusRetry   = "retry"
)

// NotificationType represents the type of notification
const (
	NotificationTypeEmail = "email"
	NotificationTypeSMS   = "sms"
	NotificationTypePush  = "push"
)

// Notification represents a notification record in the database
type Notification struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	Type        string         `json:"type" gorm:"type:varchar(50);not null;index"` // email, sms, push
	Recipient   string         `json:"recipient" gorm:"type:varchar(255);not null;index"`
	Subject     string         `json:"subject" gorm:"type:varchar(255)"`
	Body        string         `json:"body" gorm:"type:text"`
	Status      string         `json:"status" gorm:"type:varchar(50);default:'pending';index"`
	TemplateID  *uint          `json:"template_id" gorm:"index"`
	UserID      *uint          `json:"user_id" gorm:"index"`
	Metadata    string         `json:"metadata" gorm:"type:jsonb"` // Additional data as JSON
	SentAt      *time.Time     `json:"sent_at"`
	FailedAt    *time.Time     `json:"failed_at"`
	RetryCount  int            `json:"retry_count" gorm:"default:0"`
	MaxRetries  int            `json:"max_retries" gorm:"default:3"`
	ErrorMsg    string         `json:"error_msg" gorm:"type:text"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relationships
	Template *NotificationTemplate `json:"template,omitempty" gorm:"foreignKey:TemplateID"`
}

// TableName returns the table name for the Notification model
func (Notification) TableName() string {
	return "notifications"
}

// IsRetryable checks if the notification can be retried
func (n *Notification) IsRetryable() bool {
	return n.Status == NotificationStatusFailed && n.RetryCount < n.MaxRetries
}

// MarkAsSent marks the notification as successfully sent
func (n *Notification) MarkAsSent() {
	n.Status = NotificationStatusSent
	now := time.Now()
	n.SentAt = &now
	n.ErrorMsg = ""
}

// MarkAsFailed marks the notification as failed with error message
func (n *Notification) MarkAsFailed(errorMsg string) {
	n.Status = NotificationStatusFailed
	now := time.Now()
	n.FailedAt = &now
	n.ErrorMsg = errorMsg
	n.RetryCount++
}

// MarkForRetry marks the notification for retry
func (n *Notification) MarkForRetry() {
	if n.IsRetryable() {
		n.Status = NotificationStatusRetry
		n.ErrorMsg = ""
	}
}