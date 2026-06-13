package handler

import (
	"context"
	"fmt"

	"github.com/ecommerce/user-service/internal/application/command"
	"github.com/ecommerce/user-service/internal/domain/entity"
	"github.com/ecommerce/user-service/internal/domain/event"
	"github.com/ecommerce/user-service/internal/domain/repository"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/ecommerce/user-service/internal/infrastructure/messaging/kafka"
	"github.com/ecommerce/user-service/pkg/apperrors"
	"github.com/ecommerce/user-service/pkg/password"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type CreateUserHandler struct {
	userRepo      repository.UserRepository
	eventProducer *kafka.Producer
}

func NewCreateUserHandler(userRepo repository.UserRepository, eventProducer *kafka.Producer) *CreateUserHandler {
	return &CreateUserHandler{userRepo: userRepo, eventProducer: eventProducer}
}

func (h *CreateUserHandler) Handle(ctx context.Context, cmd command.CreateUserCommand) (*command.CreateUserResult, error) {
	ctx, span := otel.Tracer("user-service").Start(ctx, "CreateUserHandler.Handle")
	defer span.End()
	span.SetAttributes(attribute.String("user.email", cmd.Email))

	email, err := valueobject.NewEmail(cmd.Email)
	if err != nil {
		return nil, apperrors.ErrValidation(fmt.Sprintf("invalid email: %s", err.Error()))
	}

	exists, err := h.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		log.Error().Err(err).Str("email", cmd.Email).Msg("failed to check email existence")
		return nil, apperrors.ErrInternal(err)
	}
	if exists {
		return nil, apperrors.ErrAlreadyExists("user with this email")
	}

	hashedPw, err := password.Hash(cmd.Password)
	if err != nil {
		return nil, apperrors.ErrInternal(err)
	}

	user := entity.NewUser(email, hashedPw, cmd.FirstName, cmd.LastName)
	user.PhoneNumber = cmd.PhoneNumber

	if err := h.userRepo.Create(ctx, user); err != nil {
		log.Error().Err(err).Str("email", cmd.Email).Msg("failed to create user")
		return nil, apperrors.ErrInternal(err)
	}

	evt := event.NewUserCreatedEvent(
		user.ID.String(), user.Email.String(),
		user.FirstName, user.LastName, string(user.Role),
	)
	if err := h.eventProducer.Publish(ctx, event.TopicUserCreated, user.ID.String(), evt); err != nil {
		log.Warn().Err(err).Str("user_id", user.ID.String()).Msg("failed to publish user.created event")
	}

	log.Info().Str("user_id", user.ID.String()).Str("email", user.Email.String()).Msg("user created")
	span.SetAttributes(attribute.String("user.id", user.ID.String()))

	return &command.CreateUserResult{UserID: user.ID.String(), Email: user.Email.String()}, nil
}
