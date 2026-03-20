package usecase

import (
	"context"

	"github.com/gin-api/internal/models"
	"github.com/gin-api/internal/repository"
)

// UserUsecase defines the business logic interface for users
type UserUsecase interface {
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	FetchUsers(ctx context.Context) ([]*models.User, error)
}

type userUsecase struct {
	userRepo repository.UserRepository
}

// NewUserUsecase injects the repository into the usecase
func NewUserUsecase(u repository.UserRepository) UserUsecase {
	return &userUsecase{
		userRepo: u,
	}
}

func (u *userUsecase) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	return u.userRepo.GetByID(ctx, id)
}

func (u *userUsecase) FetchUsers(ctx context.Context) ([]*models.User, error) {
	return u.userRepo.Fetch(ctx)
}
