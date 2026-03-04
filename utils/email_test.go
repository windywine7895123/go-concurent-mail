package utils

import (
	"fmt"
	"net"
	"os"
	"testing"
	"time"
)

func TestSendEmail(t *testing.T) {
	// Ensure we have correct env vars for test, or default to localhost/1025
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		os.Setenv("SMTP_HOST", "localhost")
	}
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		os.Setenv("SMTP_PORT", "1025")
	}
	from := os.Getenv("SMTP_FROM")
	if from == "" {
		os.Setenv("SMTP_FROM", "test@example.com")
	}

	// Check if MailHog is reachable
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%s", host, port), 1*time.Second)
	if err != nil {
		t.Skipf("MailHog not reachable at %s:%s, skipping test. Ensure Docker is running and MailHog is started.", host, port)
	}
	conn.Close()

	err = SendEmail("recipient@example.com", "Test Subject", "This is a test email body.")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
