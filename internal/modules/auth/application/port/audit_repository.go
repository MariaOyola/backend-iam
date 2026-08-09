package port

import "context"

// LoginOutcome refleja el CHECK ck_audit_login_outcome de identity_audit.audit_login.
type LoginOutcome string

const (
	OutcomeSuccess         LoginOutcome = "SUCCESS"
	OutcomeInvalidPassword LoginOutcome = "INVALID_PASSWORD"
	OutcomeUserNotFound    LoginOutcome = "USER_NOT_FOUND"
	OutcomeAccountLocked   LoginOutcome = "ACCOUNT_LOCKED"
	OutcomeTokenExpired    LoginOutcome = "TOKEN_EXPIRED"
)

type AuditLoginRecord struct {
	UserID         *string
	EmailAttempted string
	Outcome        LoginOutcome
	IPAddress      *string
	UserAgent      *string
}

// AuditRepository registra cada intento de autenticación (identity_audit.audit_login).
// DEC-006: se queda local en IAM, nunca se publica al bus de eventos.
type AuditRepository interface {
	Record(ctx context.Context, rec AuditLoginRecord) error
}
