package usecase

import (
	"context"
	"time"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/auth/application/port"
	"iam-api/internal/security"
)

// RefreshUseCase implementa POST /auth/refresh. Según el contrato, la
// respuesta es igual a /auth/login pero SIN cambiar el refresh_token.
type RefreshUseCase struct {
	users  port.UserRepository
	tokens port.RefreshTokenRepository
	access port.AccessRepository
	issuer *security.TokenIssuer
}

func NewRefreshUseCase(users port.UserRepository, tokens port.RefreshTokenRepository, access port.AccessRepository, issuer *security.TokenIssuer) *RefreshUseCase {
	return &RefreshUseCase{users, tokens, access, issuer}
}

func (uc *RefreshUseCase) Execute(ctx context.Context, plainRefreshToken string) (*SessionResult, error) {
	now := time.Now()
	hash := security.HashOpaqueToken(plainRefreshToken)

	token, err := uc.tokens.FindByHash(ctx, hash)
	if err != nil {
		return nil, err
	}
	if token == nil {
		return nil, apperr.ErrTokenInvalid
	}
	if token.IsRevoked {
		return nil, apperr.ErrTokenRevoked
	}
	if !token.IsValid(now) {
		return nil, apperr.ErrTokenExpired
	}

	user, err := uc.users.FindByID(ctx, token.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil || !user.IsActive {
		return nil, apperr.ErrAccountInactive
	}

	profile, err := uc.access.GetAccessProfile(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	accessToken, expiresIn, err := uc.issuer.GenerateAccessToken(security.AccessClaims{
		Subject:          user.ID,
		Email:            user.Email,
		ActorType:        string(user.ActorType),
		ActorID:          user.ActorID,
		Roles:            profile.RoleNames(),
		TrainingCenterID: profile.TrainingCenterID,
		Features:         profile.FeatureCodes(),
	})
	if err != nil {
		return nil, apperr.ErrInternal
	}

	return &SessionResult{
		AccessToken:  accessToken,
		RefreshToken: plainRefreshToken, // no cambia, por contrato
		TokenType:    "Bearer",
		ExpiresIn:    int64(expiresIn.Seconds()),
		User: UserSummary{
			ID:               user.ID,
			Email:            user.Email,
			FullName:         user.FullName(),
			Roles:            profile.RoleNames(),
			TrainingCenterID: profile.TrainingCenterID,
			Features:         profile.FeatureCodes(),
		},
	}, nil
}
