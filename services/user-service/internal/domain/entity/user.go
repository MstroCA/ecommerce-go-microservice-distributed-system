package entity

import (
	"time"

	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/google/uuid"
)

type UserRole string

const (
	RoleAdmin    UserRole = "admin"
	RoleCustomer UserRole = "customer"
	RoleSeller   UserRole = "seller"
)

type UserStatus string

const (
	StatusActive   UserStatus = "active"
	StatusInactive UserStatus = "inactive"
	StatusBanned   UserStatus = "banned"
)

type User struct {
	ID           uuid.UUID         `json:"id"`
	Email        valueobject.Email `json:"email"`
	PasswordHash string            `json:"-"`
	FirstName    string            `json:"first_name"`
	LastName     string            `json:"last_name"`
	PhoneNumber  string            `json:"phone_number,omitempty"`
	Role         UserRole          `json:"role"`
	Status       UserStatus        `json:"status"`
	AvatarURL    string            `json:"avatar_url,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
	DeletedAt    *time.Time        `json:"deleted_at,omitempty"`
}

func NewUser(email valueobject.Email, passwordHash, firstName, lastName string) *User {
	now := time.Now().UTC()
	return &User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		FirstName:    firstName,
		LastName:     lastName,
		Role:         RoleCustomer,
		Status:       StatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (u *User) FullName() string  { return u.FirstName + " " + u.LastName }
func (u *User) IsActive() bool    { return u.Status == StatusActive }

func (u *User) Activate() {
	u.Status = StatusActive
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) Deactivate() {
	u.Status = StatusInactive
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) PromoteToAdmin() {
	u.Role = RoleAdmin
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) UpdateProfile(firstName, lastName, phoneNumber string) {
	u.FirstName = firstName
	u.LastName = lastName
	u.PhoneNumber = phoneNumber
	u.UpdatedAt = time.Now().UTC()
}

func (u *User) ChangePassword(newHash string) {
	u.PasswordHash = newHash
	u.UpdatedAt = time.Now().UTC()
}
