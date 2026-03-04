package service

import (
	"context"
	"fmt"
	"go-concurrent-mail/models"
	"go-concurrent-mail/repository"
)

type MailService interface {
	GenerateMockEmails(ctx context.Context, count int) error
}

type mailService struct {
	repo repository.MailLogRepository
}

func NewMailService(repo repository.MailLogRepository) MailService {
	return &mailService{repo: repo}
}

func (s *mailService) GenerateMockEmails(ctx context.Context, count int) error {
	logs := make([]*models.MailLog, count)
	for i := 0; i < count; i++ {
		logs[i] = &models.MailLog{
			To:      fmt.Sprintf("user%d@example.com", i+1),
			Subject: fmt.Sprintf("Mock Email %d", i+1),
			Body:    fmt.Sprintf("This is the body of mock email %d. Generated for testing.", i+1),
			Status:  "pending",
		}
	}

	return s.repo.CreateBulk(ctx, logs)
}
