-- Multi-Tenant Architecture Migration
-- Version: 001

-- Tenants table
CREATE TABLE IF NOT EXISTS tenants (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    config JSONB DEFAULT '{}',
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Tenant users relationship
CREATE TABLE IF NOT EXISTS tenant_users (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL,
    role VARCHAR(50) DEFAULT 'viewer',
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(tenant_id, user_id)
);

-- Add tenant_id to existing tables (if they exist)
DO $$
BEGIN
    -- Add tenant_id to sites table if exists
    IF EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'sites') THEN
        IF NOT EXISTS (SELECT FROM information_schema.columns WHERE table_name = 'sites' AND column_name = 'tenant_id') THEN
            ALTER TABLE sites ADD COLUMN tenant_id INTEGER REFERENCES tenants(id);
            CREATE INDEX idx_sites_tenant_id ON sites(tenant_id);
        END IF;
    END IF;

    -- Add tenant_id to events table if exists
    IF EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'events') THEN
        IF NOT EXISTS (SELECT FROM information_schema.columns WHERE table_name = 'events' AND column_name = 'tenant_id') THEN
            ALTER TABLE events ADD COLUMN tenant_id INTEGER REFERENCES tenants(id);
            CREATE INDEX idx_events_tenant_id ON events(tenant_id);
        END IF;
    END IF;
END $$;

-- Indexes
CREATE INDEX IF NOT EXISTS idx_tenants_slug ON tenants(slug);
CREATE INDEX IF NOT EXISTS idx_tenants_status ON tenants(status);
CREATE INDEX IF NOT EXISTS idx_tenant_users_tenant_id ON tenant_users(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_users_user_id ON tenant_users(user_id);

-- Insert default tenant
INSERT INTO tenants (name, slug, description, config)
VALUES ('Default', 'default', 'Default tenant', '{"is_default": true}')
ON CONFLICT (slug) DO NOTHING;
