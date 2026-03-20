package repository

import (
	"context"
	"errors"

	"github.com/gin-api/internal/models"
)

var ErrUserNotFound = errors.New("user not found")

// UserRepository defines the interfaces for the user repository abstraction
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*models.User, error)
	Fetch(ctx context.Context) ([]*models.User, error)
	Store(ctx context.Context, user *models.User) error
}

// Note: In a real project, you would implement this interface using a database
// (e.g., MySQLUserRepository, PostgresUserRepository, or MongoUserRepository)
