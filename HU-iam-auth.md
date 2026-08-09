# Historias de Usuario — iam-api / Módulo `auth`

Servicio: `iam-service` · Componente: `iam-api` · Módulo: `auth`
Arquitectura: DDD modular (Go) — `domain / application(port+usecase) / persistence(postgres) / transport(http)`
Base de datos: `design-software-develop` (PostgreSQL 16, esquemas `identity`, `session`, `rbac`, `rbac_catalog`, `identity_audit`)

---

## HU-01 — Inicio de sesión con bloqueo progresivo de cuenta

**Rama:** `hu-01-dev` (hija de `develop`)
**Commit sugerido:** `feat(iam-api): implement login use case with account lockout`

### Historia
Como **usuario registrado del sistema** (instructor, coordinador, aprendiz, admin),
quiero **iniciar sesión con mi email y contraseña**,
para **obtener un access token y un refresh token que me permitan usar la plataforma sin volver a autenticarme en cada petición**.

### Criterios de aceptación

```gherkin
Escenario: Login exitoso
  Dado un usuario activo con credenciales correctas
  Cuando envío POST /api/v1/auth/login con email y password válidos
  Entonces recibo 200 OK
  Y la respuesta contiene access_token, refresh_token, token_type "Bearer" y expires_in
  Y el usuario queda con failed_attempts en 0 y last_login_at actualizado

Escenario: Contraseña incorrecta
  Dado un usuario activo
  Cuando envío una contraseña incorrecta
  Entonces recibo 401 con code "INVALID_CREDENTIALS"
  Y se incrementa failed_attempts en identity.user
  Y se registra un intento en identity_audit.audit_login con outcome "INVALID_PASSWORD"

Escenario: Bloqueo por intentos fallidos
  Dado un usuario que acumula 5 intentos fallidos consecutivos
  Cuando falla un 5º intento
  Entonces locked_until se fija 15 minutos en el futuro
  Y cualquier login posterior dentro de esa ventana responde 401 "ACCOUNT_LOCKED"

Escenario: Usuario no existe
  Cuando el email no está registrado
  Entonces recibo 401 "INVALID_CREDENTIALS" (nunca revelamos si el email existe)
  Y se audita como "USER_NOT_FOUND" internamente
```

### Tareas técnicas realizadas
- [x] `domain/user.go`: entidad `User` con reglas de negocio `IsLocked`, `RegisterFailedAttempt` (umbrales 5→15min, 10→24h) y `RegisterSuccessfulLogin`.
- [x] `application/port/user_repository.go`, `refresh_token_repository.go`, `audit_repository.go`, `access_repository.go`: contratos que desacoplan el caso de uso de Postgres.
- [x] `application/usecase/login.go`: orquesta validación de credenciales, bloqueo, auditoría, cálculo de RBAC y emisión de tokens.
- [x] `security/password.go`: hashing bcrypt cost 12 (DEC-002).
- [x] `security/jwt.go`: emisión de access token HS256 con `features` y `roles` pre-calculados (DEC-001, DEC-004).
- [x] `security/opaque_token.go`: generación de refresh token de 256 bits + hash SHA-256 antes de persistir (DEC-003).
- [x] `persistence/postgres/user_repository.go`, `refresh_token_repository.go`, `audit_login_repository.go`, `access_repository.go`: adaptadores SQL contra `identity.user`, `session.refresh_token`, `identity_audit.audit_login`, `rbac.*`.
- [x] `transport/http/handler.go` + `routes.go`: `POST /api/v1/auth/login`.

### Evidencia de prueba (manual, vía curl)
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"coordinador@sena.edu.co","password":"password-correcto"}'
# Esperado: 200 + access_token/refresh_token

# Repetir 5 veces con password incorrecto para verificar bloqueo:
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"coordinador@sena.edu.co","password":"incorrecto"}'
# Al 5º intento: 401 ACCOUNT_LOCKED
```

### Definición de hecho (DoD)
- [x] Compila sin errores (`go build ./...`) y pasa `go vet`.
- [x] Reglas de negocio viven en `domain`, no en el handler HTTP.
- [x] No se persiste ninguna contraseña ni token en texto plano.
- [ ] Probado contra la BD real del alumno (pendiente de ejecución local).

---

## HU-02 — Renovación de sesión (refresh token)

**Rama:** `hu-02-dev` (hija de `develop`)
**Commit sugerido:** `feat(iam-api): implement refresh token use case`

### Historia
Como **usuario con sesión activa**,
quiero **renovar mi access token usando mi refresh token antes de que expire**,
para **seguir usando la plataforma sin tener que volver a escribir mi contraseña cada 15 minutos**.

### Criterios de aceptación

```gherkin
Escenario: Refresh exitoso
  Dado un refresh_token válido, no revocado y no expirado
  Cuando envío POST /api/v1/auth/refresh con ese token
  Entonces recibo 200 OK con un nuevo access_token
  Y el refresh_token de la respuesta es EXACTAMENTE el mismo que envié (no se rota)

Escenario: Refresh token revocado
  Dado un refresh_token que ya fue revocado (por logout previo)
  Cuando intento usarlo para refrescar
  Entonces recibo 401 "TOKEN_REVOKED"

Escenario: Refresh token expirado
  Dado un refresh_token cuya expires_at ya pasó (más de 7 días)
  Cuando intento usarlo
  Entonces recibo 401 "TOKEN_EXPIRED"

Escenario: Usuario desactivado desde el último login
  Dado un refresh_token válido de un usuario que fue desactivado mientras tanto
  Cuando intento refrescar
  Entonces recibo 401 "ACCOUNT_INACTIVE"
```

### Tareas técnicas realizadas
- [x] `application/usecase/refresh.go`: valida hash del token recibido contra `session.refresh_token`, verifica `is_revoked`/`expires_at`, recalcula el RBAC del usuario (por si sus roles cambiaron) y reemite solo el access token.
- [x] `persistence/postgres/refresh_token_repository.go` → método `FindByHash`.
- [x] `transport/http/handler.go` + `routes.go`: `POST /api/v1/auth/refresh`.
- [x] Reutiliza `security/jwt.go` para la reemisión del access token.

### Evidencia de prueba (manual, vía curl)
```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token-obtenido-en-HU-01>"}'
# Esperado: 200 + nuevo access_token, mismo refresh_token
```

### Definición de hecho (DoD)
- [x] No rota el refresh_token (coincide con el contrato: "igual a /login pero sin cambiar el refresh_token").
- [x] El access token nuevo refleja el RBAC actual del usuario, no el del login original.
- [ ] Probado contra la BD real del alumno (pendiente de ejecución local).

---

## HU-03 — Cierre de sesión (logout)

**Rama:** `hu-03-dev` (hija de `develop`)
**Commit sugerido:** `feat(iam-api): implement logout use case`

### Historia
Como **usuario autenticado**,
quiero **cerrar mi sesión de forma explícita**,
para **que mi refresh token quede inutilizable y nadie pueda seguir usándolo si se filtra**.

### Criterios de aceptación

```gherkin
Escenario: Logout exitoso
  Dado un refresh_token activo
  Cuando envío POST /api/v1/auth/logout con ese token
  Entonces recibo 204 sin contenido
  Y session.refresh_token.is_revoked pasa a true con revoked_at = now()

Escenario: Logout con token inexistente
  Cuando envío un refresh_token que no existe en la base de datos
  Entonces recibo 401 "TOKEN_INVALID"

Escenario: Intentar refrescar después de logout
  Dado que hice logout de un refresh_token
  Cuando intento usarlo en POST /api/v1/auth/refresh
  Entonces recibo 401 "TOKEN_REVOKED" (ver HU-02)
```

### Tareas técnicas realizadas
- [x] `application/usecase/logout.go`: busca el token por hash y lo revoca vía el puerto `RefreshTokenRepository`.
- [x] `persistence/postgres/refresh_token_repository.go` → método `Revoke` (`UPDATE ... SET is_revoked = true, revoked_at = now()`).
- [x] `transport/http/handler.go` + `routes.go`: `POST /api/v1/auth/logout` → `204 No Content`.

### Evidencia de prueba (manual, vía curl)
```bash
curl -i -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token-obtenido-en-HU-01>"}'
# Esperado: HTTP/1.1 204 No Content
```

### Definición de hecho (DoD)
- [x] El logout no requiere Authorization header extra (el contrato define este endpoint recibiendo el refresh_token en el body).
- [x] Es idempotente en el sentido de que revocar dos veces no rompe nada (segunda vez sigue devolviendo 204 si el token existe).
- [ ] Probado contra la BD real del alumno (pendiente de ejecución local).

---

## HU-04 — Consulta del perfil autenticado y sus permisos (`/auth/me`)

**Rama:** `hu-04-dev` (hija de `develop`)
**Commit sugerido:** `feat(iam-api): implement authenticated profile endpoint with RBAC resolution`

### Historia
Como **frontend (React Native)**,
quiero **consultar quién es el usuario autenticado y qué roles, features y módulos tiene**,
para **decidir qué pantallas y opciones de menú mostrarle, sin tener que decodificar el JWT manualmente en el cliente**.

### Criterios de aceptación

```gherkin
Escenario: Consulta exitosa con token válido
  Dado un access_token vigente en el header Authorization: Bearer <token>
  Cuando envío GET /api/v1/auth/me
  Entonces recibo 200 OK
  Y la respuesta incluye id, email, actor_type, roles (con su training_center_id),
    features en formato "CODE:SCOPE" y modules (módulos donde tiene al menos un feature activo)

Escenario: Token ausente
  Cuando envío GET /api/v1/auth/me sin header Authorization
  Entonces recibo 401 "TOKEN_INVALID"

Escenario: Token expirado
  Dado un access_token cuya expiración (exp) ya pasó
  Cuando envío GET /api/v1/auth/me
  Entonces recibo 401 "TOKEN_EXPIRED"

Escenario: Los permisos reflejan cambios recientes
  Dado que a un usuario se le asignó un nuevo rol después de emitido su token actual
  Cuando consulta /auth/me
  Entonces ve el nuevo rol y sus features asociados
    (la consulta se resuelve contra la base de datos, no solo leyendo el JWT)
```

### Tareas técnicas realizadas
- [x] `domain/access_profile.go`: value object `AccessProfile` (roles, features, módulos, centro de formación).
- [x] `persistence/postgres/access_repository.go`: resuelve `rbac.user_role → rbac.role_feature → rbac_catalog.feature/module`, aplicando `rbac.user_scope_override` (aditivo/restrictivo) por encima del rol base.
- [x] `application/usecase/me.go`: usa el `sub` del JWT (vía middleware) para recalcular el perfil completo desde la BD.
- [x] `transport/http/middleware.go` → `RequireAuth`: valida firma/expiración del JWT y expone los claims al handler.
- [x] `transport/http/handler.go` + `routes.go`: `GET /api/v1/auth/me` protegido por el middleware.

### Evidencia de prueba (manual, vía curl)
```bash
curl http://localhost:8080/api/v1/auth/me \
  -H "Authorization: Bearer <access_token-obtenido-en-HU-01>"
# Esperado: 200 + { id, email, actor_type, roles[], features[], modules[] }
```

### Definición de hecho (DoD)
- [x] La ruta está protegida — no responde sin un Bearer token válido.
- [x] El cálculo de permisos vive en `persistence/postgres/access_repository.go`, no duplicado en el handler.
- [ ] Probado contra la BD real del alumno (pendiente de ejecución local).

---

## Resumen de trazabilidad (para el video / PR)

| HU | Endpoint | Rama | Archivos clave |
|----|----------|------|-----------------|
| HU-01 | `POST /auth/login` | `hu-01-dev` | `domain/user.go`, `usecase/login.go` |
| HU-02 | `POST /auth/refresh` | `hu-02-dev` | `usecase/refresh.go` |
| HU-03 | `POST /auth/logout` | `hu-03-dev` | `usecase/logout.go` |
| HU-04 | `GET /auth/me` | `hu-04-dev` | `usecase/me.go`, `access_repository.go` |

Flujo sugerido para el video: mostrar cada rama `hu-0X-dev` con su commit, correr el `curl` correspondiente contra el servicio local, y mostrar el resultado en la base de datos (`identity.user`, `session.refresh_token`, `identity_audit.audit_login`) reflejando el cambio.
