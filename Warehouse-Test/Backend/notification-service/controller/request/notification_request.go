package request

// SendNotificationRequest request untuk mengirim notification
type SendNotificationRequest struct {
	UserID  uint                   `json:"user_id" validate:"required"`
	Type    string                 `json:"type" validate:"required"`
	Message string                 `json:"message" validate:"required"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// SendEmailRequest request untuk mengirim email custom
type SendEmailRequest struct {
	To      string `json:"to" validate:"required,email"`
	Subject string `json:"subject" validate:"required"`
	Body    string `json:"body" validate:"required"`
}

// SendWelcomeEmailRequest request untuk mengirim email welcome
type SendWelcomeEmailRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	UserID   uint   `json:"user_id" validate:"required"`
	Name     string `json:"name" validate:"required"`
}
