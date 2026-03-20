package repository

import (
	"context"

	"github.com/gin-api/internal/models"
)

// mockUserRepository is an in-memory repository for demonstration
type mockUserRepository struct {
	users map[string]*models.User
}

// NewMockUserRepository creates an in-memory repository
func NewMockUserRepository() UserRepository {
	return &mockUserRepository{
		users: make(map[string]*models.User),
	}
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (m *mockUserRepository) Fetch(ctx context.Context) ([]*models.User, error) {
	var userList []*models.User
	for _, user := range m.users {
		userList = append(userList, user)
	}
	return userList, nil
}

func (m *mockUserRepository) Store(ctx context.Context, user *models.User) error {
	m.users[user.ID] = user
	return nil
}
