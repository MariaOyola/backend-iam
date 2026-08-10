package port

import "context"

// EmailSender es el puerto de salida para notificaciones por correo.
// El caso de uso de reset de contraseña depende de esta abstracción,
// nunca de un proveedor concreto (SMTP real, consola de logs, SendGrid, etc.)
// — así puedes cambiar de "modo demo" a "modo real" sin tocar el dominio.
type EmailSender interface {
	SendPasswordResetLink(ctx context.Context, toEmail, resetLink string) error
}
