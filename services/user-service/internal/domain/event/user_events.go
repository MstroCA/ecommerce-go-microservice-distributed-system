package event

import (
	"time"

	"github.com/google/uuid"
)

const (
	TopicUserCreated  = "user.created"
	TopicUserUpdated  = "user.updated"
	TopicUserDeleted  = "user.deleted"
	TopicUserLoggedIn = "user.logged_in"
)

type BaseEvent struct {
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	Version    int       `json:"version"`
}

type UserCreatedEvent struct {
	BaseEvent
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
}

type UserUpdatedEvent struct {
	BaseEvent
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type UserLoggedInEvent struct {
	BaseEvent
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	IP     string `json:"ip,omitempty"`
}

func NewUserCreatedEvent(userID, email, firstName, lastName, role string) *UserCreatedEvent {
	return &UserCreatedEvent{
		BaseEvent: BaseEvent{
			EventID:    uuid.New().String(),
			EventType:  TopicUserCreated,
			OccurredAt: time.Now().UTC(),
			Version:    1,
		},
		UserID: userID, Email: email,
		FirstName: firstName, LastName: lastName, Role: role,
	}
}

func NewUserUpdatedEvent(userID, email, firstName, lastName string) *UserUpdatedEvent {
	return &UserUpdatedEvent{
		BaseEvent: BaseEvent{
			EventID:    uuid.New().String(),
			EventType:  TopicUserUpdated,
			OccurredAt: time.Now().UTC(),
			Version:    1,
		},
		UserID: userID, Email: email, FirstName: firstName, LastName: lastName,
	}
}

func NewUserLoggedInEvent(userID, email, ip string) *UserLoggedInEvent {
	return &UserLoggedInEvent{
		BaseEvent: BaseEvent{
			EventID:    uuid.New().String(),
			EventType:  TopicUserLoggedIn,
			OccurredAt: time.Now().UTC(),
			Version:    1,
		},
		UserID: userID, Email: email, IP: ip,
	}
}
