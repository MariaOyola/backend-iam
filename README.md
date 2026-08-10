# iam-api (backend Go — DDD modular)

## Requisitos
- Go 1.22+
- Tu base de datos Postgres ya corriendo (puerto 5433)

## Pasos para correrlo
```powershell
copy .env.example .env
# edita .env con tu DB_URL real
go mod tidy
go run ./cmd/server
```

## Configurar Gmail real (EMAIL_PROVIDER=smtp)
Ver la explicación completa en el mensaje del chat. Resumen:
1. Activa verificación en 2 pasos en tu cuenta de Gmail.
2. Genera una "contraseña de aplicación" en https://myaccount.google.com/apppasswords
3. En tu `.env`:
   ```
   EMAIL_PROVIDER=smtp
   SMTP_USER=tu_correo@gmail.com
   SMTP_PASSWORD=la-contraseña-de-16-caracteres-sin-espacios
   SMTP_FROM=tu_correo@gmail.com
   ```
4. Reinicia el backend y prueba `POST /auth/password-reset/request`.

Si dejas `EMAIL_PROVIDER=console` (por defecto), el link de reset se imprime
en la consola del servidor — perfecto para probar sin depender de Gmail.

## Estructura y trazabilidad por HU
Ver `HU-iam-auth.md` para el detalle de qué archivo pertenece a cada historia
de usuario y el flujo de ejecución completo de cada endpoint.
