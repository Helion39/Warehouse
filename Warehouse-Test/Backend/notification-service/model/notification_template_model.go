package model

import (
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
)

// TemplateType represents the type of notification template
const (
	TemplateTypeWelcome           = "welcome"
	TemplateTypePasswordReset     = "password_reset"
	TemplateTypeOrderConfirmation = "order_confirmation"
	TemplateTypeOrderShipped      = "order_shipped"
	TemplateTypeOrderDelivered    = "order_delivered"
	TemplateTypeLowStock          = "low_stock"
	TemplateTypeStockAlert        = "stock_alert"
	TemplateTypeUserCreated       = "user_created"
	TemplateTypeCustom            = "custom"
)

// NotificationTemplate represents a notification template
type NotificationTemplate struct {
	ID          uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string         `json:"name" gorm:"type:varchar(100);uniqueIndex;not null"`
	Type        string         `json:"type" gorm:"type:varchar(50);not null;index"`
	Subject     string         `json:"subject" gorm:"type:varchar(255);not null"`
	Body        string         `json:"body" gorm:"type:text;not null"`
	Variables   string         `json:"variables" gorm:"type:jsonb"` // JSON array of variable names
	IsActive    bool           `json:"is_active" gorm:"default:true;index"`
	Description string         `json:"description" gorm:"type:text"`
	CreatedBy   *uint          `json:"created_by" gorm:"index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at" gorm:"index"`

	// Relationships
	Notifications []Notification `json:"notifications,omitempty" gorm:"foreignKey:TemplateID"`
}

// TableName returns the table name for the NotificationTemplate model
func (NotificationTemplate) TableName() string {
	return "notification_templates"
}

// TemplateVariable represents a variable that can be used in templates
type TemplateVariable struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Type        string `json:"type"` // string, number, date, etc.
}

// GetVariables returns the parsed variables from the JSON field
func (nt *NotificationTemplate) GetVariables() ([]TemplateVariable, error) {
	if nt.Variables == "" {
		return []TemplateVariable{}, nil
	}

	var variables []TemplateVariable
	err := json.Unmarshal([]byte(nt.Variables), &variables)
	if err != nil {
		return nil, err
	}

	return variables, nil
}

// SetVariables sets the variables as JSON string
func (nt *NotificationTemplate) SetVariables(variables []TemplateVariable) error {
	jsonData, err := json.Marshal(variables)
	if err != nil {
		return err
	}

	nt.Variables = string(jsonData)
	return nil
}

// ReplaceVariables replaces template variables with actual values
func (nt *NotificationTemplate) ReplaceVariables(data map[string]interface{}) (string, string, error) {
	subject := nt.Subject
	body := nt.Body

	// Simple variable replacement - in production, consider using a proper template engine
	for key, value := range data {
		placeholder := "{{" + key + "}}"
		valueStr := ""
		
		switch v := value.(type) {
		case string:
			valueStr = v
		case int, int64, float64:
			jsonBytes, _ := json.Marshal(v)
			valueStr = string(jsonBytes)
		default:
			jsonBytes, _ := json.Marshal(v)
			valueStr = string(jsonBytes)
		}

		// Replace in subject and body
		subject = replaceAll(subject, placeholder, valueStr)
		body = replaceAll(body, placeholder, valueStr)
	}

	return subject, body, nil
}

// replaceAll is a helper function to replace all occurrences
func replaceAll(text, old, new string) string {
	// Simple string replacement - in production, use strings.ReplaceAll or template engine
	result := text
	for {
		newResult := strings.Replace(result, old, new, 1)
		if newResult == result {
			break
		}
		result = newResult
	}
	return result
}

// Predefined template variables for common use cases
var (
	WelcomeTemplateVariables = []TemplateVariable{
		{Name: "name", Description: "User's full name", Required: true, Type: "string"},
		{Name: "email", Description: "User's email address", Required: true, Type: "string"},
		{Name: "password", Description: "Temporary password", Required: false, Type: "string"},
		{Name: "login_url", Description: "Login URL", Required: false, Type: "string"},
	}

	OrderConfirmationTemplateVariables = []TemplateVariable{
		{Name: "order_id", Description: "Order ID", Required: true, Type: "string"},
		{Name: "customer_name", Description: "Customer name", Required: true, Type: "string"},
		{Name: "total_amount", Description: "Total order amount", Required: true, Type: "number"},
		{Name: "order_date", Description: "Order date", Required: true, Type: "date"},
		{Name: "items", Description: "Order items", Required: true, Type: "array"},
	}

	LowStockTemplateVariables = []TemplateVariable{
		{Name: "product_name", Description: "Product name", Required: true, Type: "string"},
		{Name: "current_stock", Description: "Current stock level", Required: true, Type: "number"},
		{Name: "minimum_stock", Description: "Minimum stock threshold", Required: true, Type: "number"},
		{Name: "warehouse_name", Description: "Warehouse name", Required: true, Type: "string"},
	}
)