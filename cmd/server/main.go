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
	"iam-api/internal/modules/auth/application/usecase"
	authpg "iam-api/internal/modules/auth/persistence/postgres"
	authhttp "iam-api/internal/modules/auth/transport/http"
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

	// --- Módulo auth: casos de uso ---
	loginUC := usecase.NewLoginUseCase(userRepo, refreshTokenRepo, auditRepo, accessRepo, hasher, issuer, cfg.JWTRefreshTTL)
	refreshUC := usecase.NewRefreshUseCase(userRepo, refreshTokenRepo, accessRepo, issuer)
	logoutUC := usecase.NewLogoutUseCase(refreshTokenRepo)
	meUC := usecase.NewMeUseCase(userRepo, accessRepo)

	// --- Módulo auth: transporte HTTP ---
	authHandler := authhttp.NewHandler(loginUC, refreshUC, logoutUC, meUC)

	// --- Router raíz + montaje del módulo ---
	mux := shared.NewRouter(db)
	authhttp.RegisterRoutes(mux, authHandler, issuer)

	addr := ":" + cfg.ServicePort
	log.Printf("iam-api escuchando en %s", addr)
	if err := http.ListenAndServe(addr, shared.WithMiddlewares(mux)); err != nil {
		log.Fatalf("el servidor se detuvo: %v", err)
	}
}
