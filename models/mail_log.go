package models

import (
	"database/sql"
	"time"

	"gorm.io/gorm"
)

type MailLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	To        string         `gorm:"not null" json:"to"`
	Subject   string         `gorm:"not null" json:"subject"`
	Body      string         `gorm:"not null" json:"body"`
	Status    string         `gorm:"default:'pending'" json:"status"` // pending, queued, sent, failed
	Attempt   int            `gorm:"default:0" json:"attempt"`
	SentAt    sql.NullTime   `json:"sent_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
