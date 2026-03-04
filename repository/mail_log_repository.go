package repository

import (
	"context"
	"database/sql"
	"go-concurrent-mail/models"
	"time"

	"gorm.io/gorm"
)

type MailLogRepository interface {
	CreateBulk(ctx context.Context, logs []*models.MailLog) error
	FetchPendingAndMarkQueued(ctx context.Context, limit int) ([]*models.MailLog, error)
	UpdateStatus(ctx context.Context, id uint, status string) error
	UpdateSent(ctx context.Context, id uint) error
	UpdateFailed(ctx context.Context, id uint, err string) error
	UpdateRetry(ctx context.Context, id uint, attempt int, err string) error
	ResetStuckEmails(ctx context.Context, duration time.Duration) error
}

type mailLogRepository struct {
	db *gorm.DB
}

func NewMailLogRepository(db *gorm.DB) MailLogRepository {
	return &mailLogRepository{db: db}
}

func (r *mailLogRepository) CreateBulk(ctx context.Context, logs []*models.MailLog) error {
	return r.db.WithContext(ctx).Create(logs).Error
}

func (r *mailLogRepository) FetchPendingAndMarkQueued(ctx context.Context, limit int) ([]*models.MailLog, error) {
	var logs []*models.MailLog

	// Transaction to ensure atomicity
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Use FOR UPDATE SKIP LOCKED to prevent other workers from picking the same rows
		if err := tx.Set("gorm:query_option", "FOR UPDATE SKIP LOCKED").
			Where("status = ?", "pending").
			Limit(limit).
			Find(&logs).Error; err != nil {
			return err
		}

		if len(logs) == 0 {
			return nil
		}

		ids := make([]uint, len(logs))
		for i, log := range logs {
			ids[i] = log.ID
		}

		// Bulk update status to queued
		if err := tx.Model(&models.MailLog{}).
			Where("id IN ?", ids).
			Update("status", "queued").Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return logs, nil
}

func (r *mailLogRepository) UpdateStatus(ctx context.Context, id uint, status string) error {
	return r.db.WithContext(ctx).Model(&models.MailLog{}).Where("id = ?", id).Update("status", status).Error
}

func (r *mailLogRepository) UpdateSent(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&models.MailLog{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":  "sent",
			"sent_at": sql.NullTime{Time: time.Now(), Valid: true},
		}).Error
}

func (r *mailLogRepository) UpdateFailed(ctx context.Context, id uint, err string) error {
	// Ideally you might want to store the error message somewhere, but for now just mark failed
	return r.db.WithContext(ctx).Model(&models.MailLog{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status": "failed",
		}).Error
}

func (r *mailLogRepository) UpdateRetry(ctx context.Context, id uint, attempt int, err string) error {
	return r.db.WithContext(ctx).Model(&models.MailLog{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":  "pending",
			"attempt": attempt,
			// "error":   err, // If we had an error column
		}).Error
}

func (r *mailLogRepository) ResetStuckEmails(ctx context.Context, duration time.Duration) error {
	threshold := time.Now().Add(-duration)
	return r.db.WithContext(ctx).Model(&models.MailLog{}).
		Where("status = ? AND updated_at < ?", "queued", threshold).
		Updates(map[string]interface{}{
			"status": "pending",
		}).Error
}
