package security

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrTokenInvalid = errors.New("TOKEN_INVALID")
	ErrTokenExpired = errors.New("TOKEN_EXPIRED")
)

// AccessClaims es el payload que viaja en el access token (DEC-001, DEC-004).
// Lleva los features y el scope de cada uno pre-calculados como "CODE:SCOPE",
// exactamente como lo consumen los servicios downstream sin llamar a IAM.
type AccessClaims struct {
	Subject          string   `json:"sub"`
	Email            string   `json:"email"`
	ActorType        string   `json:"actor_type"`
	ActorID          *string  `json:"actor_id,omitempty"`
	Roles            []string `json:"roles"`
	TrainingCenterID *string  `json:"training_center_id,omitempty"`
	Features         []string `json:"features"`
	jwt.RegisteredClaims
}

// TokenIssuer firma y verifica access tokens HS256 con la clave del servicio.
type TokenIssuer struct {
	signingKey []byte
	accessTTL  time.Duration
}

func NewTokenIssuer(signingKey string, accessTTL time.Duration) *TokenIssuer {
	return &TokenIssuer{signingKey: []byte(signingKey), accessTTL: accessTTL}
}

// GenerateAccessToken firma un JWT HS256 con TTL corto (recomendado 15 min).
func (t *TokenIssuer) GenerateAccessToken(c AccessClaims) (string, time.Duration, error) {
	now := time.Now()
	c.RegisteredClaims = jwt.RegisteredClaims{
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(t.accessTTL)),
		Subject:   c.Subject,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	signed, err := token.SignedString(t.signingKey)
	if err != nil {
		return "", 0, err
	}
	return signed, t.accessTTL, nil
}

// Verify valida la firma y expiración de un access token y devuelve sus claims.
func (t *TokenIssuer) Verify(tokenString string) (*AccessClaims, error) {
	claims := &AccessClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(tok *jwt.Token) (interface{}, error) {
		return t.signingKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}
	if !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}
