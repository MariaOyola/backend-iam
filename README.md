# iam-api (backend Go — DDD modular)

## Requisitos
- Go 1.22+
- Tu base de datos Postgres ya corriendo (docker-compose del proyecto `design-software-iam-db`, puerto 5433)

## Pasos para correrlo

1. Copia el archivo de entorno y ajusta la contraseña si hace falta:
   ```bash
   cp .env.example .env
   ```
   Ojo: la contraseña de tu `.env.develop` tiene caracteres especiales (`$$`, `#`).
   Si `DB_URL` falla al conectar, prueba con la contraseña URL-encoded:
   `Dev%40D%24%24gn2026%23local`

2. Descarga las dependencias:
   ```bash
   go mod download
   ```

3. Corre el servicio:
   ```bash
   go run ./cmd/server
   ```
   Deberías ver: `iam-api escuchando en :8080`

4. Prueba que está vivo:
   ```bash
   curl http://localhost:8080/health
   curl http://localhost:8080/health/ready
   ```

## Probar las 4 HU con curl

```bash
# HU-01: Login (necesitas un usuario real ya sembrado en identity.user)
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"TU_EMAIL","password":"TU_PASSWORD"}'

# Guarda el access_token y el refresh_token de la respuesta anterior

# HU-02: Refresh
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"PEGA_AQUI_EL_REFRESH_TOKEN"}'

# HU-04: Me (requiere el access_token)
curl http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer PEGA_AQUI_EL_ACCESS_TOKEN"

# HU-03: Logout
curl -i -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"PEGA_AQUI_EL_REFRESH_TOKEN"}'
```

## Si tu tabla `identity.user` está vacía

El login necesita al menos un usuario con `password_hash` en formato bcrypt.
Puedes generar uno rápido en Go (o pídeme un pequeño script `seed` y te lo hago).

## Estructura
Ver el documento `HU-iam-auth.md` que te compartí antes: ahí está el mapeo
completo de qué archivo pertenece a qué historia de usuario y el flujo de
ejecución de cada endpoint.
