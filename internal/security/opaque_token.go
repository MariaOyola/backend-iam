package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// GenerateOpaqueToken crea una cadena aleatoria de alta entropía (256 bits)
// para usar como refresh token o token de reset de contraseña.
// El valor en texto plano SOLO se entrega una vez al cliente; nunca se persiste.
func GenerateOpaqueToken() (string, error) {
	buf := make([]byte, 32) // 256 bits de entropía
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// HashOpaqueToken calcula el digest SHA-256 de un token en texto plano.
// DEC-003: los refresh tokens se persisten como hash, nunca en texto plano.
// SHA-256 es suficiente (no bcrypt) porque el token ya es aleatorio de alta
// entropía y no proviene de un diccionario humano.
func HashOpaqueToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}
