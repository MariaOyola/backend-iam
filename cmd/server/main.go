// cmd/server/main.go es el composition root: el ÚNICO lugar del proyecto
// donde se instancian implementaciones concretas y se "cablean" entre sí.
// Todo lo demás (domain, application, transport) depende de abstracciones.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"

	"iam-api/internal/config"
	authport "iam-api/internal/modules/auth/application/port"
	authusecase "iam-api/internal/modules/auth/application/usecase"
	authpg "iam-api/internal/modules/auth/persistence/postgres"
	authhttp "iam-api/internal/modules/auth/transport/http"
	usersusecase "iam-api/internal/modules/users/application/usecase"
	userspg "iam-api/internal/modules/users/persistence/postgres"
	usershttp "iam-api/internal/modules/users/transport/http"
	"iam-api/internal/notification"
	"iam-api/internal/security"
	shared "iam-api/internal/transport/http"
)

func main() {
	cfg := config.Load()

	if cfg.DBURL == "" {
		log.Fatal("DB_URL es requerido (ver .env.example)")
	}
	if cfg.JWTSigningKey == "" {
		log.Fatal("JWT_SIGNING_KEY es requerido (ver .env.example)")
	}

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatalf("no se pudo abrir la conexión a la BD: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatalf("no se pudo conectar a iam_db: %v", err)
	}
	log.Println("conexión a la base de datos establecida")

	// --- Seguridad (kernel compartido) ---
	hasher := security.NewPasswordHasher(cfg.BcryptCost)
	issuer := security.NewTokenIssuer(cfg.JWTSigningKey, cfg.JWTAccessTTL)

	// --- Módulo auth: persistencia (adaptadores Postgres) ---
	userRepo := authpg.NewUserRepository(db)
	refreshTokenRepo := authpg.NewRefreshTokenRepository(db)
	auditRepo := authpg.NewAuditLoginRepository(db)
	accessRepo := authpg.NewAccessRepository(db)

	passwordResetRepo := authpg.NewPasswordResetRepository(db)

	// --- Notificación por correo (password reset) ---
	emailSender := buildEmailSender(cfg)

	// --- Módulo auth: casos de uso ---
	loginUC := authusecase.NewLoginUseCase(userRepo, refreshTokenRepo, auditRepo, accessRepo, hasher, issuer, cfg.JWTRefreshTTL)
	refreshUC := authusecase.NewRefreshUseCase(userRepo, refreshTokenRepo, accessRepo, issuer)
	logoutUC := authusecase.NewLogoutUseCase(refreshTokenRepo)
	meUC := authusecase.NewMeUseCase(userRepo, accessRepo)
	requestResetUC := authusecase.NewRequestPasswordResetUseCase(userRepo, passwordResetRepo, emailSender, cfg.PasswordResetURL)
	confirmResetUC := authusecase.NewConfirmPasswordResetUseCase(userRepo, passwordResetRepo, refreshTokenRepo, hasher)

	// --- Módulo auth: transporte HTTP ---
	authHandler := authhttp.NewHandler(loginUC, refreshUC, logoutUC, meUC)
	passwordResetHandler := authhttp.NewPasswordResetHandler(requestResetUC, confirmResetUC)

	// --- Módulo users: persistencia ---
	userAdminRepo := userspg.NewUserAdminRepository(db)
	roleRepo := userspg.NewRoleRepository(db)
	sessionRepo := userspg.NewSessionRepository(db)

	// --- Módulo users: casos de uso ---
	listUsersUC := usersusecase.NewListUsersUseCase(userAdminRepo)
	createUserUC := usersusecase.NewCreateUserUseCase(userAdminRepo, roleRepo, hasher)
	getUserUC := usersusecase.NewGetUserUseCase(userAdminRepo)
	deactivateUserUC := usersusecase.NewDeactivateUserUseCase(userAdminRepo, sessionRepo)
	assignRoleUC := usersusecase.NewAssignRoleUseCase(roleRepo)
	revokeRoleUC := usersusecase.NewRevokeRoleUseCase(roleRepo)
	listSessionsUC := usersusecase.NewListSessionsUseCase(sessionRepo)

	// --- Módulo users: transporte HTTP ---
	usersHandler := usershttp.NewHandler(listUsersUC, createUserUC, getUserUC, deactivateUserUC, assignRoleUC, revokeRoleUC, listSessionsUC)

	// --- Router raíz + montaje de módulos ---
	mux := shared.NewRouter(db)
	authhttp.RegisterRoutes(mux, authHandler, passwordResetHandler, issuer)
	usershttp.RegisterRoutes(mux, usersHandler, issuer)

	addr := ":" + cfg.ServicePort
	log.Printf("iam-api escuchando en %s", addr)
	if err := http.ListenAndServe(addr, shared.WithMiddlewares(mux)); err != nil {
		log.Fatalf("el servidor se detuvo: %v", err)
	}
}

// buildEmailSender decide qué implementación de EmailSender usar según
// EMAIL_PROVIDER: "console" (por defecto, para desarrollo/demo) o "smtp"
// (envío real, ej. Gmail con contraseña de aplicación).
func buildEmailSender(cfg config.Config) authport.EmailSender {
	if cfg.EmailProvider == "smtp" {
		if cfg.SMTPUser == "" || cfg.SMTPPassword == "" || cfg.SMTPFrom == "" {
			log.Println("EMAIL_PROVIDER=smtp pero faltan SMTP_USER/SMTP_PASSWORD/SMTP_FROM; usando modo consola")
			return notification.NewConsoleEmailSender()
		}
		log.Printf("Envío de correo: SMTP real vía %s (from: %s)", cfg.SMTPHost, cfg.SMTPFrom)
		return notification.NewSMTPEmailSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom)
	}
	log.Println("Envío de correo: modo CONSOLA (el link de reset se imprime en este log, no se envía de verdad)")
	return notification.NewConsoleEmailSender()
}
