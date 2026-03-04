package utils

import (
	"log"
	"time"
)

// SendEmailMock simulates sending an email by logging the details.
func SendEmailMock(to string, subject string, body string) error {
	log.Printf("MOCK EMAIL SENT | To: %s | Subject: %s | BodyLen: %d", to, subject, len(body))
	// Simulate network delay
	time.Sleep(100 * time.Millisecond)
	return nil
}
