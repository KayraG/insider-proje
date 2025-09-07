package services

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"

	"insider-project/internal/models"
)

// MockUserRepository is a simple mock implementation of UserRepository
type MockUserRepository struct {
	users map[string]*models.User
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[string]*models.User),
	}
}

func (m *MockUserRepository) Create(ctx context.Context, user *models.User) error {
	user.ID = int64(len(m.users) + 1)
	m.users[user.Email] = user
	return nil
}

func (m *MockUserRepository) GetByID(ctx context.Context, id int64) (*models.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	user, exists := m.users[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *MockUserRepository) Update(ctx context.Context, user *models.User) error {
	m.users[user.Email] = user
	return nil
}

func (m *MockUserRepository) Delete(ctx context.Context, id int64) error {
	for email, user := range m.users {
		if user.ID == id {
			delete(m.users, email)
			return nil
		}
	}
	return errors.New("user not found")
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*models.User, error) {
	users := make([]*models.User, 0, len(m.users))
	for _, user := range m.users {
		users = append(users, user)
	}
	return users, nil
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

func TestUserService_CreateUser(t *testing.T) {
	mockRepo := NewMockUserRepository()
	logger := zerolog.Nop()
	service := NewUserService(mockRepo, logger)

	req := &models.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
		Role:     models.RoleUser,
	}

	user, err := service.CreateUser(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if user == nil {
		t.Fatal("Expected user to be created")
	}
	if user.Username != req.Username {
		t.Errorf("Expected username %s, got %s", req.Username, user.Username)
	}
	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}
	if user.Role != req.Role {
		t.Errorf("Expected role %s, got %s", req.Role, user.Role)
	}
	if user.PasswordHash == "" {
		t.Error("Expected password hash to be set")
	}
}

func TestUserService_Authenticate(t *testing.T) {
	mockRepo := NewMockUserRepository()
	logger := zerolog.Nop()
	service := NewUserService(mockRepo, logger)

	// Create a user first
	user := &models.User{
		Username:     "testuser",
		Email:        "test@example.com",
		PasswordHash: "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password123
		Role:         models.RoleUser,
	}
	mockRepo.Create(context.Background(), user)

	req := &models.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	authResponse, err := service.Authenticate(context.Background(), req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if authResponse == nil {
		t.Fatal("Expected auth response")
	}
	if authResponse.User == nil {
		t.Fatal("Expected user in auth response")
	}
	if authResponse.AccessToken == "" {
		t.Error("Expected access token")
	}
	if authResponse.RefreshToken == "" {
		t.Error("Expected refresh token")
	}
}
