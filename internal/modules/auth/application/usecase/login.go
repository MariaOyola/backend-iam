package usecase

import (
	"context"
	"time"

	"iam-api/internal/apperr"
	"iam-api/internal/modules/auth/application/port"
	"iam-api/internal/security"
)

// LoginUseCase implementa POST /auth/login del contrato iam-api.
type LoginUseCase struct {
	users      port.UserRepository
	tokens     port.RefreshTokenRepository
	audit      port.AuditRepository
	access     port.AccessRepository
	hasher     *security.PasswordHasher
	issuer     *security.TokenIssuer
	refreshTTL time.Duration
}

func NewLoginUseCase(
	users port.UserRepository,
	tokens port.RefreshTokenRepository,
	audit port.AuditRepository,
	access port.AccessRepository,
	hasher *security.PasswordHasher,
	issuer *security.TokenIssuer,
	refreshTTL time.Duration,
) *LoginUseCase {
	return &LoginUseCase{users, tokens, audit, access, hasher, issuer, refreshTTL}
}

func (uc *LoginUseCase) Execute(ctx context.Context, email, password string, actx AuthContext) (*SessionResult, error) {
	now := time.Now()

	user, err := uc.users.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		_ = uc.audit.Record(ctx, port.AuditLoginRecord{
			EmailAttempted: email, Outcome: port.OutcomeUserNotFound,
			IPAddress: actx.IPAddress, UserAgent: actx.UserAgent,
		})
		// No revelamos si el email existe o no: mismo error que password inválida.
		return nil, apperr.ErrInvalidCredentials
	}

	if user.IsLocked(now) {
		_ = uc.audit.Record(ctx, port.AuditLoginRecord{
			UserID: &user.ID, EmailAttempted: email, Outcome: port.OutcomeAccountLocked,
			IPAddress: actx.IPAddress, UserAgent: actx.UserAgent,
		})
		return nil, apperr.ErrAccountLocked
	}

	if !user.IsActive {
		return nil, apperr.ErrAccountInactive
	}

	if !uc.hasher.Compare(user.PasswordHash, password) {
		failedAttempts, lockedUntil := user.RegisterFailedAttempt(now)
		_ = uc.users.RegisterFailedAttempt(ctx, user.ID, failedAttempts, lockedUntil)
		_ = uc.audit.Record(ctx, port.AuditLoginRecord{
			UserID: &user.ID, EmailAttempted: email, Outcome: port.OutcomeInvalidPassword,
			IPAddress: actx.IPAddress, UserAgent: actx.UserAgent,
		})
		return nil, apperr.ErrInvalidCredentials
	}

	// Credenciales válidas: reset de intentos fallidos + last_login_at.
	user.RegisterSuccessfulLogin(now)
	if err := uc.users.RegisterSuccessfulLogin(ctx, user.ID, now); err != nil {
		return nil, err
	}
	_ = uc.audit.Record(ctx, port.AuditLoginRecord{
		UserID: &user.ID, EmailAttempted: email, Outcome: port.OutcomeSuccess,
		IPAddress: actx.IPAddress, UserAgent: actx.UserAgent,
	})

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

	plainRefresh, err := security.GenerateOpaqueToken()
	if err != nil {
		return nil, apperr.ErrInternal
	}
	refreshRecord := buildRefreshToken(user.ID, plainRefresh, actx, now, uc.refreshTTL)
	if err := uc.tokens.Create(ctx, refreshRecord); err != nil {
		return nil, err
	}

	return &SessionResult{
		AccessToken:  accessToken,
		RefreshToken: plainRefresh,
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
