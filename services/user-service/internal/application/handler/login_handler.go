package handler

import (
	"context"

	"github.com/ecommerce/user-service/internal/application/command"
	"github.com/ecommerce/user-service/internal/domain/repository"
	"github.com/ecommerce/user-service/internal/domain/valueobject"
	"github.com/ecommerce/user-service/pkg/apperrors"
	jwtpkg "github.com/ecommerce/user-service/pkg/jwt"
	"github.com/ecommerce/user-service/pkg/password"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
)

type LoginHandler struct {
	userRepo   repository.UserRepository
	jwtManager *jwtpkg.Manager
}

func NewLoginHandler(userRepo repository.UserRepository, jwtManager *jwtpkg.Manager) *LoginHandler {
	return &LoginHandler{userRepo: userRepo, jwtManager: jwtManager}
}

func (h *LoginHandler) Handle(ctx context.Context, cmd command.LoginCommand) (*command.LoginResult, error) {
	ctx, span := otel.Tracer("user-service").Start(ctx, "LoginHandler.Handle")
	defer span.End()

	email, err := valueobject.NewEmail(cmd.Email)
	if err != nil {
		return nil, apperrors.ErrValidation("invalid email format")
	}

	user, err := h.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return nil, apperrors.ErrUnauthorized("invalid credentials")
		}
		return nil, apperrors.ErrInternal(err)
	}

	if !user.IsActive() {
		return nil, apperrors.ErrForbidden("account is not active")
	}

	if !password.Verify(cmd.Password, user.PasswordHash) {
		return nil, apperrors.ErrUnauthorized("invalid credentials")
	}

	tokens, err := h.jwtManager.GenerateTokenPair(
		user.ID.String(), user.Email.String(), string(user.Role),
	)
	if err != nil {
		log.Error().Err(err).Str("user_id", user.ID.String()).Msg("failed to generate tokens")
		return nil, apperrors.ErrInternal(err)
	}

	log.Info().Str("user_id", user.ID.String()).Str("email", user.Email.String()).Msg("user logged in")

	return &command.LoginResult{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    tokens.ExpiresAt,
		UserID:       user.ID.String(),
		Email:        user.Email.String(),
		Role:         string(user.Role),
	}, nil
}
