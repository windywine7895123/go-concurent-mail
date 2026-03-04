package utils

import (
	"fmt"
	"net/smtp"
	"os"
)

// SendEmail sends a simple text email using the configured SMTP server.
func SendEmail(to string, subject string, body string) error {
	from := os.Getenv("SMTP_FROM")
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	address := fmt.Sprintf("%s:%s", host, port)

	// In MailHog (and local setups), authentication is often nil.
	// If auth is required, use smtp.PlainAuth
	var auth smtp.Auth

	// Construct the email headers and body properly
	msg := []byte(fmt.Sprintf("To: %s\r\n"+
		"Subject: %s\r\n"+
		"\r\n"+
		"%s\r\n", to, subject, body))

	err := smtp.SendMail(address, auth, from, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email to %s: %w", to, err)
	}

	return nil
}
