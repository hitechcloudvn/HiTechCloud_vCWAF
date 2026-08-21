-- GraphQL Security Migration
-- Version: 004

-- GraphQL Configurations
CREATE TABLE IF NOT EXISTS graphql_configs (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    endpoint VARCHAR(500),
    max_depth INTEGER DEFAULT 10,
    max_complexity INTEGER DEFAULT 1000,
    max_aliases INTEGER DEFAULT 5,
    max_batch_queries INTEGER DEFAULT 10,
    introspection_enabled BOOLEAN DEFAULT false,
    field_access_rules JSONB DEFAULT '{}',
    rate_limit_per_query INTEGER DEFAULT 100,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- GraphQL Query Logs
CREATE TABLE IF NOT EXISTS graphql_logs (
    id SERIAL PRIMARY KEY,
    config_id INTEGER REFERENCES graphql_configs(id),
    site_id INTEGER,
    query TEXT,
    variables JSONB,
    depth INTEGER,
    complexity INTEGER,
    action VARCHAR(50),
    ip INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_graphql_configs_site_id ON graphql_configs(site_id);
CREATE INDEX IF NOT EXISTS idx_graphql_configs_tenant_id ON graphql_configs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_graphql_logs_created_at ON graphql_logs(created_at);
