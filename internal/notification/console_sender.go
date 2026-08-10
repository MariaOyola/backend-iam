// Package notification contiene las implementaciones concretas del puerto
// EmailSender (definido en modules/auth/application/port). Vive fuera de
// cualquier módulo porque es un adaptador de infraestructura transversal,
// igual que internal/security.
package notification

import (
	"context"
	"log"
)

// ConsoleEmailSender "envía" el correo imprimiéndolo en la consola del
// servidor. Es el sender por defecto para desarrollo/demo/video: permite
// probar el flujo COMPLETO de recuperación de contraseña sin configurar
// ningún proveedor SMTP real.
type ConsoleEmailSender struct{}

func NewConsoleEmailSender() *ConsoleEmailSender { return &ConsoleEmailSender{} }

func (s *ConsoleEmailSender) SendPasswordResetLink(ctx context.Context, toEmail, resetLink string) error {
	log.Printf(`
================ EMAIL SIMULADO (modo consola) ================
Para:    %s
Asunto:  Recupera tu contraseña
Cuerpo:
  Recibimos una solicitud para restablecer tu contraseña.
  Copia este link (válido 1 hora) y úsalo en /auth/password-reset/confirm:

  %s
=================================================================
`, toEmail, resetLink)
	return nil
}
