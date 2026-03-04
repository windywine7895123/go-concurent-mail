package repository

import (
	"context"
	"go-concurrent-mail/models"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type UserRepositoryTestSuite struct {
	suite.Suite
	mock sqlmock.Sqlmock
	db   *gorm.DB
	repo UserRepository
}

func (s *UserRepositoryTestSuite) SetupTest() {
	db, mock, err := sqlmock.New()
	s.Require().NoError(err)

	dialector := mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	})

	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	s.Require().NoError(err)

	s.mock = mock
	s.db = gormDB
	s.repo = NewUserRepository(s.db)
}

func (s *UserRepositoryTestSuite) TestCreateSuccess() {
	user := &models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}

	s.mock.ExpectBegin()
	s.mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO `users` (`username`,`email`,`created_at`,`updated_at`,`deleted_at`) VALUES (?,?,?,?,?)")).
		WithArgs(user.Username, user.Email, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	s.mock.ExpectCommit()

	err := s.repo.Create(context.Background(), user)

	assert.NoError(s.T(), err)
	assert.Equal(s.T(), uint(1), user.ID)
	assert.NoError(s.T(), s.mock.ExpectationsWereMet())
}

func (s *UserRepositoryTestSuite) TestCreateError() {
	user := &models.User{
		Username: "testuser",
		Email:    "test@example.com",
	}

	s.mock.ExpectBegin()
	s.mock.ExpectExec(regexp.QuoteMeta(
		"INSERT INTO `users` (`username`,`email`,`created_at`,`updated_at`,`deleted_at`) VALUES (?,?,?,?,?)")).
		WithArgs(user.Username, user.Email, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnError(gorm.ErrInvalidData)
	s.mock.ExpectRollback()

	err := s.repo.Create(context.Background(), user)

	assert.Error(s.T(), err)
	assert.NoError(s.T(), s.mock.ExpectationsWereMet())
}

func TestUserRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(UserRepositoryTestSuite))
}
