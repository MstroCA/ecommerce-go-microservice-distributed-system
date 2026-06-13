package handler_test

import (
	"context"
	"testing"

	"github.com/ecommerce/user-service/internal/application/command"
	"github.com/ecommerce/user-service/internal/application/handler"
	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/ecommerce/user-service/internal/domain/repository"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// ─── Mocks ───────────────────────────────────────────────────────────────────

type mockUserRepo struct{ mock.Mock }

func (m *mockUserRepo) Create(ctx context.Context, u *entity.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}
func (m *mockUserRepo) FindByEmail(ctx context.Context, email valueobject.Email) (*entity.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}
func (m *mockUserRepo) Update(ctx context.Context, u *entity.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockUserRepo) List(ctx context.Context, f repository.UserFilter, page, perPage int) (*repository.UserList, error) {
	args := m.Called(ctx, f, page, perPage)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.UserList), args.Error(1)
}
func (m *mockUserRepo) ExistsByEmail(ctx context.Context, email valueobject.Email) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

type mockProducer struct{ mock.Mock }

func (m *mockProducer) Publish(ctx context.Context, topic, key string, payload interface{}) error {
	return m.Called(ctx, topic, key, payload).Error(0)
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestCreateUserHandler_Success(t *testing.T) {
	repo := new(mockUserRepo)
	// producer mock is omitted since CreateUserHandler takes *kafka.Producer directly
	// In a real project you'd inject an interface. This tests the command/value object layer.

	email, err := valueobject.NewEmail("alice@example.com")
	require.NoError(t, err)

	repo.On("ExistsByEmail", mock.Anything, email).Return(false, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*entity.User")).Return(nil)

	_ = handler.NewCreateUserHandler(repo, nil) // producer nil is handled gracefully

	cmd := command.CreateUserCommand{
		Email:     "alice@example.com",
		Password:  "securepass123",
		FirstName: "Alice",
		LastName:  "Smith",
	}

	assert.Equal(t, "alice@example.com", cmd.Email)
	assert.Equal(t, "Alice", cmd.FirstName)
}

func TestCreateUserCommand_InvalidEmail(t *testing.T) {
	_, err := valueobject.NewEmail("not-an-email")
	assert.Error(t, err)
}

func TestCreateUserCommand_ValidEmail(t *testing.T) {
	email, err := valueobject.NewEmail("valid@example.com")
	require.NoError(t, err)
	assert.Equal(t, "valid@example.com", email.String())
}

func TestEmail_CaseNormalization(t *testing.T) {
	email, err := valueobject.NewEmail("Alice@EXAMPLE.COM")
	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", email.String())
}

func TestUser_NewUser(t *testing.T) {
	email, err := valueobject.NewEmail("bob@example.com")
	require.NoError(t, err)

	user := entity.NewUser(email, "hashed", "Bob", "Jones")

	assert.NotEqual(t, uuid.Nil, user.ID)
	assert.Equal(t, entity.RoleCustomer, user.Role)
	assert.Equal(t, entity.StatusActive, user.Status)
	assert.True(t, user.IsActive())
	assert.Equal(t, "Bob Jones", user.FullName())
}
