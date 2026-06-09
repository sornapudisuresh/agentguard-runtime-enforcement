# Authentication

JWT-based authentication with multi-tenant organizations, role-based access control, and refresh token rotation.

## Roles

| Role       | Description              |
|------------|--------------------------|
| Admin      | Organization administrator |
| Doctor     | Clinical user            |
| Support    | Support staff            |
| AI-Agent   | Automated agent identity |
| Approver   | Approval workflow actor  |

## Database tables

- `app.organizations` — tenants
- `app.users` — users scoped to an organization
- `app.roles` — seeded role catalog
- `app.user_roles` — user ↔ role assignments per organization
- `app.refresh_tokens` — hashed refresh tokens (rotation on use)

## Endpoints

### POST /api/v1/auth/signup

Creates a new organization and its first user. Defaults to the **Admin** role when `roles` is omitted.

```json
{
  "organization_name": "Acme Health",
  "organization_slug": "acme",
  "email": "admin@acme.com",
  "password": "securepass",
  "roles": ["Admin"]
}
```

### POST /api/v1/auth/login

```json
{
  "organization_slug": "acme",
  "email": "admin@acme.com",
  "password": "securepass"
}
```

### POST /api/v1/auth/refresh

Rotates the refresh token and returns a new access/refresh pair.

```json
{
  "refresh_token": "<refresh_token>"
}
```

### GET /api/v1/auth/me

Requires `Authorization: Bearer <access_token>`.

Returns the current user, roles from the database, and roles embedded in the JWT.

### GET /api/v1/admin/ping

Example route protected by `Authenticate` + `RequireRoles(Admin)`.

## JWT claims

Access tokens (HS256) include:

| Claim   | Description                    |
|---------|--------------------------------|
| `sub`   | User ID                        |
| `org_id`| Organization ID (tenant)       |
| `email` | User email                     |
| `roles` | Role names for this tenant     |

## Middleware

```go
authenticate := auth.Authenticate(tokenManager)

// Any authenticated user
mux.Handle("GET /api/v1/auth/me", authenticate(http.HandlerFunc(handler.Me)))

// Admin only
mux.Handle("GET /api/v1/admin/ping", chain(
    authenticate,
    auth.RequireRoles(models.RoleAdmin),
)(http.HandlerFunc(adminPing)))

// Role helpers
auth.UserIDFromContext(ctx)
auth.OrganizationIDFromContext(ctx)
auth.RolesFromContext(ctx)
auth.HasRole(ctx, models.RoleDoctor)
```

## Environment

| Variable          | Default                 |
|-------------------|-------------------------|
| `JWT_SECRET`      | `dev-insecure-change-me`|
| `JWT_ACCESS_TTL`  | `15m`                   |
| `JWT_REFRESH_TTL` | `168h` (7 days)         |

## Try it

### PowerShell (Windows)

In PowerShell, `curl` is an alias for `Invoke-WebRequest`. Use one of these approaches:

**Option A — single line with `curl.exe` (real curl):**

```powershell
curl.exe -s -X POST http://localhost:8081/api/v1/auth/signup -H "Content-Type: application/json" -d "{\"organization_name\":\"Acme\",\"organization_slug\":\"acme\",\"email\":\"admin@acme.com\",\"password\":\"securepass\"}"
```

```powershell
curl.exe -s -X POST http://localhost:8081/api/v1/auth/login -H "Content-Type: application/json" -d "{\"organization_slug\":\"acme\",\"email\":\"admin@acme.com\",\"password\":\"securepass\"}"
```

**Option B — native `Invoke-RestMethod`:**

```powershell
Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/auth/signup `
  -ContentType "application/json" `
  -Body '{"organization_name":"Acme","organization_slug":"acme","email":"admin@acme.com","password":"securepass"}'
```

```powershell
$login = Invoke-RestMethod -Method POST -Uri http://localhost:8081/api/v1/auth/login `
  -ContentType "application/json" `
  -Body '{"organization_slug":"acme","email":"admin@acme.com","password":"securepass"}'

$login.tokens.access_token
```

```powershell
Invoke-RestMethod -Uri http://localhost:8081/api/v1/auth/me `
  -Headers @{ Authorization = "Bearer $($login.tokens.access_token)" }
```

### Bash (Linux / macOS / Git Bash)

```bash
curl -s -X POST http://localhost:8081/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"organization_name":"Acme","organization_slug":"acme","email":"admin@acme.com","password":"securepass"}'
```

```bash
curl -s -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"organization_slug":"acme","email":"admin@acme.com","password":"securepass"}'
```

If auth tables are missing (Postgres volume created before Phase 2), reset and restart:

```powershell
make -C docker clean
make -C docker up
```
