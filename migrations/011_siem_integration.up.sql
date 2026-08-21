-- SIEM Integration Migration
-- Version: 011

-- SIEM Configurations
CREATE TABLE IF NOT EXISTS siem_configs (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    url VARCHAR(500),
    api_key VARCHAR(500),
    token VARCHAR(500),
    index_name VARCHAR(255),
    source_type VARCHAR(255),
    format VARCHAR(50) DEFAULT 'json',
    batch_size INTEGER DEFAULT 100,
    flush_interval INTEGER DEFAULT 5,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- SIEM Logs
CREATE TABLE IF NOT EXISTS siem_logs (
    id SERIAL PRIMARY KEY,
    config_id INTEGER REFERENCES siem_configs(id),
    event_type VARCHAR(100),
    payload JSONB,
    status VARCHAR(50),
    error TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_siem_configs_tenant_id ON siem_configs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_siem_configs_type ON siem_configs(type);
CREATE INDEX IF NOT EXISTS idx_siem_logs_created_at ON siem_logs(created_at);
