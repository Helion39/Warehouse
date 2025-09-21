package service

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"strings"

	"warehouse-project-go/notification-service/configs"

	"gopkg.in/gomail.v2"
)

// EmailServiceInterface interface untuk email service
type EmailServiceInterface interface {
	SendWelcomeEmail(ctx context.Context, payload EmailPayload) error
	SendResetPasswordEmail(ctx context.Context, payload EmailPayload) error
	SendCustomEmail(ctx context.Context, to, subject, body string) error
}

// emailService implementasi email service
type emailService struct {
	config configs.Email
}

// NewEmailService membuat instance baru dari email service
func NewEmailService(config configs.Email) EmailServiceInterface {
	return &emailService{
		config: config,
	}
}

// SendWelcomeEmail mengirim email welcome untuk user baru
func (e *emailService) SendWelcomeEmail(ctx context.Context, payload EmailPayload) error {
	subject := "Selamat Datang di Warehouse Management System"

	// Template HTML untuk email welcome
	htmlTemplate := `
	<!DOCTYPE html>
	<html>
	<head>
		<meta charset="UTF-8">
		<title>Selamat Datang</title>
		<style>
			body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
			.container { max-width: 600px; margin: 0 auto; padding: 20px; }
			.header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
			.content { padding: 20px; background-color: #f9f9f9; }
			.footer { text-align: center; padding: 20px; color: #666; font-size: 12px; }
			.button { display: inline-block; padding: 10px 20px; background-color: #4CAF50; color: white; text-decoration: none; border-radius: 5px; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h1>Selamat Datang!</h1>
			</div>
			<div class="content">
				<h2>Halo {{.Name}},</h2>
				<p>Selamat datang di Warehouse Management System! Akun Anda telah berhasil dibuat.</p>
				<p><strong>Email:</strong> {{.Email}}</p>
				<p><strong>Password:</strong> {{.Password}}</p>
				<p>Silakan login dengan kredensial di atas dan jangan lupa untuk mengganti password Anda setelah login pertama kali.</p>
				<br>
				<p>Terima kasih telah bergabung dengan kami!</p>
			</div>
			<div class="footer">
				<p>Email ini dikirim otomatis, mohon tidak membalas email ini.</p>
			</div>
		</div>
	</body>
	</html>`

	// Parse template
	tmpl, err := template.New("welcome").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse email template: %v", err)
	}

	// Execute template dengan data
	var body strings.Builder
	err = tmpl.Execute(&body, payload)
	if err != nil {
		return fmt.Errorf("failed to execute email template: %v", err)
	}

	// Kirim email
	err = e.SendCustomEmail(ctx, payload.Email, subject, body.String())
	if err != nil {
		log.Printf("Failed to send welcome email: %v", err)
		return fmt.Errorf("failed to send welcome email: %v", err)
	}

	log.Printf("Welcome email sent successfully to %s", payload.Email)
	log.Printf("Email config: Host=%s, Port=%d, User=%s, From=%s", e.config.Host, e.config.Port, e.config.User, e.config.From)
	return nil
}

// SendResetPasswordEmail mengirim email reset password
func (e *emailService) SendResetPasswordEmail(ctx context.Context, payload EmailPayload) error {
	subject := "Reset Password - Warehouse Management System"

	// Template HTML untuk email reset password
	htmlTemplate := `
	<!DOCTYPE html>
	<html>
	<head>
		<meta charset="UTF-8">
		<title>Reset Password</title>
		<style>
			body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
			.container { max-width: 600px; margin: 0 auto; padding: 20px; }
			.header { background-color: #f44336; color: white; padding: 20px; text-align: center; }
			.content { padding: 20px; background-color: #f9f9f9; }
			.footer { text-align: center; padding: 20px; color: #666; font-size: 12px; }
			.button { display: inline-block; padding: 10px 20px; background-color: #f44336; color: white; text-decoration: none; border-radius: 5px; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="header">
				<h1>Reset Password</h1>
			</div>
			<div class="content">
				<h2>Halo {{.Name}},</h2>
				<p>Anda telah meminta reset password untuk akun Anda.</p>
				<p><strong>Email:</strong> {{.Email}}</p>
				<p><strong>Password Baru:</strong> {{.Password}}</p>
				<p>Silakan login dengan password baru di atas dan jangan lupa untuk mengganti password Anda setelah login.</p>
				<br>
				<p>Jika Anda tidak meminta reset password ini, silakan abaikan email ini.</p>
			</div>
			<div class="footer">
				<p>Email ini dikirim otomatis, mohon tidak membalas email ini.</p>
			</div>
		</div>
	</body>
	</html>`

	// Parse template
	tmpl, err := template.New("reset_password").Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("failed to parse email template: %v", err)
	}

	// Execute template dengan data
	var body strings.Builder
	err = tmpl.Execute(&body, payload)
	if err != nil {
		return fmt.Errorf("failed to execute email template: %v", err)
	}

	// Kirim email
	err = e.SendCustomEmail(ctx, payload.Email, subject, body.String())
	if err != nil {
		return fmt.Errorf("failed to send reset password email: %v", err)
	}

	log.Printf("Reset password email sent successfully to %s", payload.Email)
	return nil
}

// SendCustomEmail mengirim email custom
func (e *emailService) SendCustomEmail(ctx context.Context, to, subject, body string) error {
	// Validasi konfigurasi email
	if e.config.Host == "" || e.config.User == "" || e.config.Password == "" {
		return fmt.Errorf("email configuration is incomplete: Host=%s, User=%s", e.config.Host, e.config.User)
	}

	log.Printf("Sending email to: %s, Subject: %s", to, subject)
	log.Printf("SMTP Config: %s:%d, User: %s", e.config.Host, e.config.Port, e.config.User)

	// Buat message
	m := gomail.NewMessage()
	m.SetHeader("From", e.config.From)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	// Buat dialer
	d := gomail.NewDialer(e.config.Host, e.config.Port, e.config.User, e.config.Password)

	// Kirim email
	if err := d.DialAndSend(m); err != nil {
		log.Printf("SMTP Error: %v", err)
		return fmt.Errorf("failed to send email: %v", err)
	}

	log.Printf("Email sent successfully via SMTP")
	return nil
}
