# Multi-Tenant User Management System (Go + PostgreSQL)

A starter implementation for the supplied assignment. Stack: Go, Gin, GORM, PostgreSQL, bcrypt, JWT.

## Run locally
1. Copy `.env.example` to `.env` and replace both JWT secrets with random secrets of 32+ characters.
2. Run `docker compose up --build`.
3. API: `http://localhost:8080`; health: `GET /health`.
4. OpenAPI contract: `docs/openapi.yaml`.

The compose file initializes the database using SQL files in `migrations/`. The Go application also runs GORM AutoMigrate for local convenience. For production, use a versioned migration runner and disable runtime schema migration.

## Demo seed
Tenant `demo`, permission catalog and tenant Admin role are seeded. Register a user with `/api/v1/auth/register`, then assign the seeded Admin role through the database or add an administrative bootstrap workflow. No default user password is shipped.

## Main endpoints
- `POST /api/v1/tenants` - create tenant `{ "name":"Acme", "code":"acme" }`
- `POST /api/v1/auth/register` - `{ "email":"user@acme.test", "password":"StrongPass123", "name":"User", "tenant_id":1 }`
- `POST /api/v1/auth/login` - same email/password and tenant_id; returns access and refresh JWTs
- `POST /api/v1/auth/refresh` - authenticated route; `{ "refresh_token":"..." }`
- `POST /api/v1/auth/logout` - authenticated route; revoke refresh token
- `GET /api/v1/users?page=1&limit=20&q=alex` - requires `user:read`
- `POST /api/v1/users` - requires `user:create`
- `PUT /api/v1/users/{id}` - requires `user:update`
- `DELETE /api/v1/users/{id}` - requires `user:delete`
- `POST /api/v1/roles` - `{ "name":"Support", "permissions":["user:read"] }`
- `POST /api/v1/roles/{id}/assign/{user_id}` - assign tenant role
- `GET /api/v1/audit-logs` - requires `audit:read`

All authenticated endpoints require `Authorization: Bearer <access_token>`. Tenant context is taken from the JWT, never a request parameter.

## Walkthrough
1. `cmd/api/main.go` loads configuration, opens PostgreSQL, initializes schema and starts Gin.
2. `internal/config` centralizes environment configuration and token lifetimes.
3. `internal/models` defines tenants, global users, memberships, tenant roles, permissions, assignments, refresh tokens and audit events.
4. `internal/security` creates/verifies HS256 JWTs and hashes refresh tokens before persistence.
5. `internal/httpapi/router.go` wires public and protected endpoints.
6. `middleware.go` authenticates the access token, verifies active tenant/membership, then performs RBAC checks. Invalid/missing JWT is 401; missing permission is 403.
7. `handlers.go` contains request validation, tenant-scoped queries, password hashing, token rotation, soft delete and audit writes.
8. SQL migrations create normalized tables, constraints and indexes and seed permission codes.

## Important implementation notes
- `users` are global identities; `memberships` allow one identity in multiple tenants.
- `roles` are tenant-specific. Role assignment and membership checks always include tenant_id.
- Soft deletion is implemented through GORM's `DeletedAt`.
- For a strict non-disclosure policy, resource lookups must return 404 when the record is not a member of the caller's tenant.
- The starter has a compact handler-centric implementation. Extract business logic into service/repository packages and add transactions before production deployment.
- Add rate limiting, request IDs, structured logs, CSRF protections where cookie auth is used, TLS termination, secret manager, token-family reuse detection and integration tests before production.
- Permission caching is documented as a scale-out step, not enabled in this starter.
- Tenant status update/suspend and explicit permission administration endpoints are natural extensions; status is stored and enforced at authentication.

## Tests
Run `go test ./...`. Add PostgreSQL-backed integration tests using a disposable database to verify that Tenant A cannot read/update/delete Tenant B's users and that permission failures return 403. Unit tests for JWT parsing can be added under `internal/security`.
