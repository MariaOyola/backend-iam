package notification

import (
	"context"
	"fmt"
	"net/smtp"
)

// SMTPEmailSender envía el correo real vía SMTP (ej. Gmail).
// Requiere que la cuenta tenga verificación en 2 pasos activada y una
// "contraseña de aplicación" generada en:
// https://myaccount.google.com/apppasswords
//
// smtp.SendMail (stdlib de Go) sube la conexión a TLS automáticamente
// (STARTTLS) si el servidor lo soporta — Gmail lo soporta en el puerto 587.
type SMTPEmailSender struct {
	host, port, user, password, from string
}

func NewSMTPEmailSender(host, port, user, password, from string) *SMTPEmailSender {
	return &SMTPEmailSender{host: host, port: port, user: user, password: password, from: from}
}

func (s *SMTPEmailSender) SendPasswordResetLink(ctx context.Context, toEmail, resetLink string) error {
	subject := "Recupera tu contraseña"
	body := fmt.Sprintf(
		"Hola,\r\n\r\nRecibimos una solicitud para restablecer tu contraseña.\r\nHaz clic en el siguiente enlace (válido 1 hora):\r\n\r\n%s\r\n\r\nSi no fuiste tú, ignora este mensaje.",
		resetLink,
	)
	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		s.from, toEmail, subject, body,
	))

	auth := smtp.PlainAuth("", s.user, s.password, s.host)
	addr := s.host + ":" + s.port
	return smtp.SendMail(addr, auth, s.from, []string{toEmail}, msg)
}
