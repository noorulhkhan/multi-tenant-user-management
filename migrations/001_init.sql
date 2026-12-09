CREATE TABLE IF NOT EXISTS tenants (id BIGSERIAL PRIMARY KEY, name VARCHAR(150) NOT NULL, code VARCHAR(60) NOT NULL UNIQUE, status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK(status IN ('active','suspended')), created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS users (id BIGSERIAL PRIMARY KEY, email VARCHAR(255) NOT NULL UNIQUE, password_hash TEXT NOT NULL, name VARCHAR(150) NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), deleted_at TIMESTAMPTZ);
CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at);
CREATE TABLE IF NOT EXISTS memberships (id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id), user_id BIGINT NOT NULL REFERENCES users(id), created_at TIMESTAMPTZ DEFAULT now(), UNIQUE(tenant_id,user_id));
CREATE INDEX IF NOT EXISTS idx_memberships_tenant_user ON memberships(tenant_id,user_id);
CREATE TABLE IF NOT EXISTS roles (id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id), name VARCHAR(100) NOT NULL, description TEXT, created_at TIMESTAMPTZ DEFAULT now(), UNIQUE(tenant_id,name));
CREATE TABLE IF NOT EXISTS permissions (id BIGSERIAL PRIMARY KEY, code VARCHAR(120) NOT NULL UNIQUE, description TEXT);
CREATE TABLE IF NOT EXISTS role_permissions (role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE, permission_id BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE, PRIMARY KEY(role_id,permission_id));
CREATE TABLE IF NOT EXISTS user_roles (id BIGSERIAL PRIMARY KEY, tenant_id BIGINT NOT NULL REFERENCES tenants(id), user_id BIGINT NOT NULL REFERENCES users(id), role_id BIGINT NOT NULL REFERENCES roles(id), UNIQUE(tenant_id,user_id,role_id));
CREATE INDEX IF NOT EXISTS idx_user_roles_lookup ON user_roles(tenant_id,user_id,role_id);
CREATE TABLE IF NOT EXISTS refresh_tokens (id BIGSERIAL PRIMARY KEY, user_id BIGINT NOT NULL REFERENCES users(id), tenant_id BIGINT NOT NULL REFERENCES tenants(id), token_hash VARCHAR(64) NOT NULL UNIQUE, expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ DEFAULT now());
CREATE INDEX IF NOT EXISTS idx_refresh_token_lookup ON refresh_tokens(token_hash,tenant_id);
CREATE TABLE IF NOT EXISTS audit_logs (id BIGSERIAL PRIMARY KEY, tenant_id BIGINT REFERENCES tenants(id), actor_user_id BIGINT REFERENCES users(id), action VARCHAR(100) NOT NULL, target_type VARCHAR(80), target_id VARCHAR(80), created_at TIMESTAMPTZ DEFAULT now());
CREATE INDEX IF NOT EXISTS idx_audit_tenant_created ON audit_logs(tenant_id,created_at DESC);
INSERT INTO permissions(code,description) VALUES
('user:create','Create users'),('user:read','Read users'),('user:update','Update users'),('user:delete','Soft-delete users'),
('role:create','Create roles'),('role:assign','Assign roles'),('audit:read','Read audit logs')
ON CONFLICT(code) DO NOTHING;
