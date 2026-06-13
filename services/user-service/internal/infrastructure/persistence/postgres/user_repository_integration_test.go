//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	postgresrepo "github.com/ecommerce/user-service/internal/infrastructure/persistence/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestUserRepository_Integration(t *testing.T) {
	ctx := context.Background()

	req := tc.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(30 * time.Second),
	}

	pgContainer, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)
	defer pgContainer.Terminate(ctx)

	host, err := pgContainer.Host(ctx)
	require.NoError(t, err)
	port, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err)

	dsn := "host=" + host + " port=" + port.Port() + " user=test password=test dbname=testdb sslmode=disable"

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	_, err = pool.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
		CREATE TYPE user_role   AS ENUM ('admin', 'customer', 'seller');
		CREATE TYPE user_status AS ENUM ('active', 'inactive', 'banned');
		CREATE TABLE users (
			id            UUID         PRIMARY KEY DEFAULT uuid_generate_v4(),
			email         VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			first_name    VARCHAR(50)  NOT NULL,
			last_name     VARCHAR(50)  NOT NULL,
			phone_number  VARCHAR(20),
			role          user_role    NOT NULL DEFAULT 'customer',
			status        user_status  NOT NULL DEFAULT 'active',
			avatar_url    TEXT,
			created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			deleted_at    TIMESTAMPTZ
		);
	`)
	require.NoError(t, err)

	repo := postgresrepo.NewUserRepository(pool)

	t.Run("Create_and_FindByID", func(t *testing.T) {
		email, err := valueobject.NewEmail("test@example.com")
		require.NoError(t, err)

		user := entity.NewUser(email, "hashed_pw", "John", "Doe")

		err = repo.Create(ctx, user)
		require.NoError(t, err)

		found, err := repo.FindByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, user.ID, found.ID)
		assert.Equal(t, "test@example.com", found.Email.String())
		assert.Equal(t, "John", found.FirstName)
	})

	t.Run("ExistsByEmail_true", func(t *testing.T) {
		email, err := valueobject.NewEmail("test@example.com")
		require.NoError(t, err)
		exists, err := repo.ExistsByEmail(ctx, email)
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("ExistsByEmail_false", func(t *testing.T) {
		email, err := valueobject.NewEmail("nobody@example.com")
		require.NoError(t, err)
		exists, err := repo.ExistsByEmail(ctx, email)
		require.NoError(t, err)
		assert.False(t, exists)
	})

	t.Run("FindByEmail", func(t *testing.T) {
		email, err := valueobject.NewEmail("another@example.com")
		require.NoError(t, err)
		user2 := entity.NewUser(email, "pw2", "Jane", "Smith")
		require.NoError(t, repo.Create(ctx, user2))

		found, err := repo.FindByEmail(ctx, email)
		require.NoError(t, err)
		assert.Equal(t, user2.ID, found.ID)
	})

	t.Run("Delete_soft", func(t *testing.T) {
		email, err := valueobject.NewEmail("delete@example.com")
		require.NoError(t, err)
		user3 := entity.NewUser(email, "pw3", "Del", "Me")
		require.NoError(t, repo.Create(ctx, user3))

		require.NoError(t, repo.Delete(ctx, user3.ID))

		_, err = repo.FindByID(ctx, user3.ID)
		assert.Error(t, err)
	})
}
