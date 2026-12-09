# Design document

## Architecture
Gin exposes versioned REST endpoints. Handlers validate transport input and map HTTP responses; services are the intended home for business transactions and policy; repositories isolate persistence. GORM currently provides persistence operations and PostgreSQL is the shared relational store. Split handler/service/repository files by domain as the codebase grows.

## Tenant isolation
The tenant is selected during login, embedded in signed JWT claims, and thereafter read only from validated claims. Middleware verifies the signature, token type, tenant status and membership. Every tenant-owned read/write must include `tenant_id` in its predicate. A missing membership or target is returned as 404 for resource access to avoid disclosing another tenant's records. Never accept tenant_id from query/body on authenticated tenant routes.

## RBAC and tokens
Roles belong to one tenant. User-role assignments include tenant_id; role permissions map reusable `resource:action` permission codes. Access tokens are short-lived; refresh tokens are longer-lived, stored only as SHA-256 hashes, rotated on refresh and revocable on logout. Access JWTs are signed with HS256 and distinct access/refresh secrets.

## Scaling
Use tenant-leading composite indexes, bounded pagination, DB connection pooling and a permission cache keyed by (tenant,user,permission) with short TTL and invalidation on role/permission changes. Add read replicas for reporting, partition audit logs by time/tenant at scale, and move audit delivery to an outbox/queue for durable asynchronous processing.

## Trade-offs and next steps
This assignment starter favors clarity and a single shared schema. Production hardening should add explicit service/repository interfaces, transaction boundaries, rate limiting, password reset/MFA, refresh-token family reuse detection, structured logging/tracing, cache invalidation, migration tooling, secret manager integration and comprehensive integration tests. Tenant and user administration endpoints should be protected by a platform-admin authorization model.
