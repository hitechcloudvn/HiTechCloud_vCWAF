-- JWT Security Migration
-- Version: 003

-- JWT Configuration
CREATE TABLE IF NOT EXISTS jwt_configs (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    issuer VARCHAR(500),
    audience VARCHAR(500),
    secret VARCHAR(500),
    public_key TEXT,
    algorithm VARCHAR(50) DEFAULT 'HS256',
    expiration INTEGER DEFAULT 3600,
    refresh_enabled BOOLEAN DEFAULT false,
    refresh_expiration INTEGER DEFAULT 86400,
    claims_mapping JSONB DEFAULT '{}',
    required_claims JSONB DEFAULT '[]',
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Revoked JWTs
CREATE TABLE IF NOT EXISTS revoked_jwts (
    id SERIAL PRIMARY KEY,
    jti VARCHAR(255) NOT NULL,
    revoked_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    reason VARCHAR(255),
    UNIQUE(jti)
);

-- JWT Audit Log
CREATE TABLE IF NOT EXISTS jwt_audit_log (
    id SERIAL PRIMARY KEY,
    jti VARCHAR(255),
    action VARCHAR(50),
    ip INET,
    user_agent TEXT,
    details JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_jwt_configs_site_id ON jwt_configs(site_id);
CREATE INDEX IF NOT EXISTS idx_jwt_configs_tenant_id ON jwt_configs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_revoked_jwts_jti ON revoked_jwts(jti);
CREATE INDEX IF NOT EXISTS idx_revoked_jwts_expires_at ON revoked_jwts(expires_at);
CREATE INDEX IF NOT EXISTS idx_jwt_audit_log_created_at ON jwt_audit_log(created_at);
