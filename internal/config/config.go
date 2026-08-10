// Package config centraliza la carga de variables de entorno del servicio.
// Es intencionalmente el único lugar del proyecto que lee os.Getenv:
// el resto de capas reciben la configuración ya resuelta por inyección.
package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config agrupa toda la configuración necesaria para levantar iam-api.
// Nombres alineados con el contrato del componente (07-api/.../iam-api).
type Config struct {
	ServicePort      string
	DBURL            string
	JWTSigningKey    string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
	BcryptCost       int
	MaxLoginAttempts int
	LogLevel         string

	// Notificación por correo (password reset). EmailProvider: "console" | "smtp".
	EmailProvider    string
	SMTPHost         string
	SMTPPort         string
	SMTPUser         string
	SMTPPassword     string
	SMTPFrom         string
	PasswordResetURL string // URL del frontend donde el usuario pega el token
}

// Load lee un archivo .env (si existe) y luego el entorno real,
// que siempre tiene prioridad sobre el .env (útil para Docker/CI).
func Load() Config {
	_ = godotenv.Load() // si no existe .env, seguimos con el entorno del SO

	return Config{
		ServicePort:      getEnv("SERVICE_PORT", "8080"),
		DBURL:            getEnv("DB_URL", ""),
		JWTSigningKey:    getEnv("JWT_SIGNING_KEY", ""),
		JWTAccessTTL:     getEnvDuration("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:    getEnvDuration("JWT_REFRESH_TTL", 7*24*time.Hour),
		BcryptCost:       getEnvInt("BCRYPT_COST", 12),
		MaxLoginAttempts: getEnvInt("MAX_LOGIN_ATTEMPTS", 5),
		LogLevel:         getEnv("LOG_LEVEL", "info"),

		EmailProvider:    getEnv("EMAIL_PROVIDER", "console"),
		SMTPHost:         getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:         getEnv("SMTP_PORT", "587"),
		SMTPUser:         getEnv("SMTP_USER", ""),
		SMTPPassword:     getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:         getEnv("SMTP_FROM", ""),
		PasswordResetURL: getEnv("PASSWORD_RESET_URL", "http://localhost:3000/reset-password"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
