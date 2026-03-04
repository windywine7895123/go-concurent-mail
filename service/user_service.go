package service

import (
	"context"
	"go-concurrent-mail/models"
	"go-concurrent-mail/repository"

	"go.opentelemetry.io/otel"
	"gorm.io/gorm"
)

const tracerName = "user-service"

type UserService interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByID(ctx context.Context, id uint) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]models.User, error)
}

type userService struct {
	repo repository.UserRepository
	db   *gorm.DB
}

func NewUserService(repo repository.UserRepository, db *gorm.DB) UserService {
	return &userService{
		repo: repo,
		db:   db,
	}
}

func (s *userService) CreateUser(ctx context.Context, user *models.User) error {
	tr := otel.Tracer(tracerName)
	ctx, span := tr.Start(ctx, "CreateUser")
	defer span.End()

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Use transaction-aware repository
		repo := s.repo.WithTx(tx)
		if err := repo.Create(ctx, user); err != nil {
			return err
		}
		return nil
	})
}

func (s *userService) GetUserByID(ctx context.Context, id uint) (*models.User, error) {
	tr := otel.Tracer(tracerName)
	ctx, span := tr.Start(ctx, "GetUserByID")
	defer span.End()

	return s.repo.FindByID(ctx, id)
}

func (s *userService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	tr := otel.Tracer(tracerName)
	ctx, span := tr.Start(ctx, "GetAllUsers")
	defer span.End()

	return s.repo.FindAll(ctx)
}
