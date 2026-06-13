package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/ecommerce/user-service/internal/domain/repository"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/ecommerce/user-service/pkg/apperrors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
	ctx, span := otel.Tracer("user-service").Start(ctx, "UserRepository.Create")
	defer span.End()

	_, err := r.pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, first_name, last_name, phone_number, role, status, avatar_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		user.ID, user.Email.String(), user.PasswordHash,
		user.FirstName, user.LastName, nullableString(user.PhoneNumber),
		string(user.Role), string(user.Status), nullableString(user.AvatarURL),
		user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	ctx, span := otel.Tracer("user-service").Start(ctx, "UserRepository.FindByID")
	defer span.End()
	span.SetAttributes(attribute.String("user.id", id.String()))

	row := r.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, first_name, last_name, phone_number,
		       role, status, avatar_url, created_at, updated_at, deleted_at
		FROM users WHERE id = $1 AND deleted_at IS NULL`, id)

	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound("user")
		}
		span.RecordError(err)
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return user, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email valueobject.Email) (*entity.User, error) {
	ctx, span := otel.Tracer("user-service").Start(ctx, "UserRepository.FindByEmail")
	defer span.End()

	row := r.pool.QueryRow(ctx, `
		SELECT id, email, password_hash, first_name, last_name, phone_number,
		       role, status, avatar_url, created_at, updated_at, deleted_at
		FROM users WHERE email = $1 AND deleted_at IS NULL`, email.String())

	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound("user")
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *entity.User) error {
	result, err := r.pool.Exec(ctx, `
		UPDATE users
		SET first_name = $1, last_name = $2, phone_number = $3,
		    status = $4, avatar_url = $5, updated_at = $6
		WHERE id = $7 AND deleted_at IS NULL`,
		user.FirstName, user.LastName, nullableString(user.PhoneNumber),
		string(user.Status), nullableString(user.AvatarURL), time.Now().UTC(), user.ID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound("user")
	}
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result, err := r.pool.Exec(ctx,
		`UPDATE users SET deleted_at = $1, updated_at = $1 WHERE id = $2 AND deleted_at IS NULL`,
		now, id,
	)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound("user")
	}
	return nil
}

func (r *UserRepository) List(ctx context.Context, filter repository.UserFilter, page, perPage int) (*repository.UserList, error) {
	offset := (page - 1) * perPage
	where := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	idx := 1

	if filter.Role != "" {
		where += fmt.Sprintf(" AND role = $%d", idx)
		args = append(args, string(filter.Role))
		idx++
	}
	if filter.Status != "" {
		where += fmt.Sprintf(" AND status = $%d", idx)
		args = append(args, string(filter.Status))
		idx++
	}

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM users "+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}

	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, email, password_hash, first_name, last_name, phone_number,
		       role, status, avatar_url, created_at, updated_at, deleted_at
		FROM users %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		where, idx, idx+1), args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return &repository.UserList{
		Users: users,
		Pagination: repository.Pagination{Page: page, PerPage: perPage, Total: total},
	}, nil
}

func (r *UserRepository) ExistsByEmail(ctx context.Context, email valueobject.Email) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`,
		email.String(),
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check email exists: %w", err)
	}
	return exists, nil
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanUser(s scanner) (*entity.User, error) {
	var u entity.User
	var emailStr, role, status string
	var phone, avatar *string
	var deletedAt *time.Time

	if err := s.Scan(
		&u.ID, &emailStr, &u.PasswordHash,
		&u.FirstName, &u.LastName, &phone,
		&role, &status, &avatar,
		&u.CreatedAt, &u.UpdatedAt, &deletedAt,
	); err != nil {
		return nil, err
	}

	email, err := valueobject.NewEmail(emailStr)
	if err != nil {
		return nil, fmt.Errorf("invalid stored email: %w", err)
	}

	u.Email = email
	u.Role = entity.UserRole(role)
	u.Status = entity.UserStatus(status)
	if phone != nil {
		u.PhoneNumber = *phone
	}
	if avatar != nil {
		u.AvatarURL = *avatar
	}
	u.DeletedAt = deletedAt
	return &u, nil
}

func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
