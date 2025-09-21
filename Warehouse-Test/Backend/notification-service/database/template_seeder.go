package database

import (
	"warehouse-project-go/notification-service/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

// SeedNotificationTemplates seeds the database with default notification templates
func SeedNotificationTemplates(db *gorm.DB) error {
	templates := []model.NotificationTemplate{
		{
			Name:        "welcome_email",
			Type:        model.TemplateTypeWelcome,
			Subject:     "Welcome to Warehouse Management System - {{name}}",
			Body:        getWelcomeEmailTemplate(),
			Variables:   `[{"name":"name","description":"User's full name","required":true,"type":"string"},{"name":"email","description":"User's email address","required":true,"type":"string"},{"name":"password","description":"Temporary password","required":false,"type":"string"},{"name":"login_url","description":"Login URL","required":false,"type":"string"}]`,
			IsActive:    true,
			Description: "Welcome email template for new users",
		},
		{
			Name:        "order_confirmation",
			Type:        model.TemplateTypeOrderConfirmation,
			Subject:     "Order Confirmation - Order #{{order_id}}",
			Body:        getOrderConfirmationTemplate(),
			Variables:   `[{"name":"order_id","description":"Order ID","required":true,"type":"string"},{"name":"customer_name","description":"Customer name","required":true,"type":"string"},{"name":"total_amount","description":"Total order amount","required":true,"type":"number"},{"name":"order_date","description":"Order date","required":true,"type":"date"}]`,
			IsActive:    true,
			Description: "Order confirmation email template",
		},
		{
			Name:        "low_stock_alert",
			Type:        model.TemplateTypeLowStock,
			Subject:     "Low Stock Alert - {{product_name}}",
			Body:        getLowStockAlertTemplate(),
			Variables:   `[{"name":"product_name","description":"Product name","required":true,"type":"string"},{"name":"current_stock","description":"Current stock level","required":true,"type":"number"},{"name":"minimum_stock","description":"Minimum stock threshold","required":true,"type":"number"},{"name":"warehouse_name","description":"Warehouse name","required":true,"type":"string"}]`,
			IsActive:    true,
			Description: "Low stock alert email template",
		},
		{
			Name:        "password_reset",
			Type:        model.TemplateTypePasswordReset,
			Subject:     "Password Reset Request - Warehouse Management System",
			Body:        getPasswordResetTemplate(),
			Variables:   `[{"name":"name","description":"User's full name","required":true,"type":"string"},{"name":"reset_url","description":"Password reset URL","required":true,"type":"string"},{"name":"expiry_time","description":"Reset link expiry time","required":true,"type":"string"}]`,
			IsActive:    true,
			Description: "Password reset email template",
		},
		{
			Name:        "user_created",
			Type:        model.TemplateTypeUserCreated,
			Subject:     "New User Account Created - {{name}}",
			Body:        getUserCreatedTemplate(),
			Variables:   `[{"name":"name","description":"User's full name","required":true,"type":"string"},{"name":"email","description":"User's email address","required":true,"type":"string"},{"name":"role","description":"User's role","required":true,"type":"string"},{"name":"created_by","description":"Admin who created the user","required":true,"type":"string"}]`,
			IsActive:    true,
			Description: "User account creation notification template",
		},
	}

	for _, template := range templates {
		var existingTemplate model.NotificationTemplate
		err := db.Where("name = ?", template.Name).First(&existingTemplate).Error
		
		if err == gorm.ErrRecordNotFound {
			// Template doesn't exist, create it
			if err := db.Create(&template).Error; err != nil {
				log.Errorf("[SeedNotificationTemplates] Failed to create template %s: %v", template.Name, err)
				return err
			}
			log.Infof("[SeedNotificationTemplates] Created template: %s", template.Name)
		} else if err != nil {
			log.Errorf("[SeedNotificationTemplates] Error checking template %s: %v", template.Name, err)
			return err
		} else {
			log.Infof("[SeedNotificationTemplates] Template %s already exists, skipping", template.Name)
		}
	}

	log.Info("[SeedNotificationTemplates] Notification templates seeded successfully")
	return nil
}

func getWelcomeEmailTemplate() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Welcome to Warehouse Management System</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #0073EA;">Welcome to Warehouse Management System!</h2>
        
        <p>Dear {{name}},</p>
        
        <p>Welcome to our Warehouse Management System! Your account has been successfully created.</p>
        
        <div style="background-color: #f7f7f7; padding: 15px; border-radius: 5px; margin: 20px 0;">
            <p><strong>Account Details:</strong></p>
            <p>Email: {{email}}</p>
            {{#if password}}
            <p>Temporary Password: {{password}}</p>
            <p style="color: #e74c3c;"><em>Please change your password after first login.</em></p>
            {{/if}}
        </div>
        
        {{#if login_url}}
        <p>
            <a href="{{login_url}}" style="background-color: #0073EA; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Login to Your Account</a>
        </p>
        {{/if}}
        
        <p>If you have any questions, please don't hesitate to contact our support team.</p>
        
        <p>Best regards,<br>Warehouse Management Team</p>
    </div>
</body>
</html>`
}

func getOrderConfirmationTemplate() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Order Confirmation</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #00C875;">Order Confirmation</h2>
        
        <p>Dear {{customer_name}},</p>
        
        <p>Thank you for your order! We have received your order and it is being processed.</p>
        
        <div style="background-color: #f7f7f7; padding: 15px; border-radius: 5px; margin: 20px 0;">
            <p><strong>Order Details:</strong></p>
            <p>Order ID: #{{order_id}}</p>
            <p>Order Date: {{order_date}}</p>
            <p>Total Amount: ${{total_amount}}</p>
        </div>
        
        <p>You will receive another email with tracking information once your order has been shipped.</p>
        
        <p>Thank you for your business!</p>
        
        <p>Best regards,<br>Warehouse Management Team</p>
    </div>
</body>
</html>`
}

func getLowStockAlertTemplate() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Low Stock Alert</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #e74c3c;">Low Stock Alert</h2>
        
        <p>Dear Warehouse Manager,</p>
        
        <p>This is an automated alert to inform you that a product is running low on stock.</p>
        
        <div style="background-color: #fff3cd; padding: 15px; border-radius: 5px; margin: 20px 0; border-left: 4px solid #ffc107;">
            <p><strong>Product Details:</strong></p>
            <p>Product: {{product_name}}</p>
            <p>Warehouse: {{warehouse_name}}</p>
            <p>Current Stock: {{current_stock}}</p>
            <p>Minimum Threshold: {{minimum_stock}}</p>
        </div>
        
        <p style="color: #e74c3c;"><strong>Action Required:</strong> Please restock this product as soon as possible to avoid stockouts.</p>
        
        <p>Best regards,<br>Warehouse Management System</p>
    </div>
</body>
</html>`
}

func getPasswordResetTemplate() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Password Reset Request</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #0073EA;">Password Reset Request</h2>
        
        <p>Dear {{name}},</p>
        
        <p>We received a request to reset your password for your Warehouse Management System account.</p>
        
        <div style="background-color: #f7f7f7; padding: 15px; border-radius: 5px; margin: 20px 0;">
            <p>Click the button below to reset your password:</p>
            <p>
                <a href="{{reset_url}}" style="background-color: #0073EA; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Reset Password</a>
            </p>
            <p><small>This link will expire in {{expiry_time}}.</small></p>
        </div>
        
        <p>If you didn't request this password reset, please ignore this email. Your password will remain unchanged.</p>
        
        <p>For security reasons, please do not share this email with anyone.</p>
        
        <p>Best regards,<br>Warehouse Management Team</p>
    </div>
</body>
</html>`
}

func getUserCreatedTemplate() string {
	return `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>New User Account Created</title>
</head>
<body style="font-family: Arial, sans-serif; line-height: 1.6; color: #333;">
    <div style="max-width: 600px; margin: 0 auto; padding: 20px;">
        <h2 style="color: #0073EA;">New User Account Created</h2>
        
        <p>Dear {{name}},</p>
        
        <p>A new user account has been created for you in the Warehouse Management System.</p>
        
        <div style="background-color: #f7f7f7; padding: 15px; border-radius: 5px; margin: 20px 0;">
            <p><strong>Account Information:</strong></p>
            <p>Name: {{name}}</p>
            <p>Email: {{email}}</p>
            <p>Role: {{role}}</p>
            <p>Created by: {{created_by}}</p>
        </div>
        
        <p>You will receive a separate email with your login credentials shortly.</p>
        
        <p>If you have any questions about your new account, please contact your administrator.</p>
        
        <p>Best regards,<br>Warehouse Management Team</p>
    </div>
</body>
</html>`
}