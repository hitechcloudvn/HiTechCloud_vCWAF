-- Syslog Integration Migration
-- Version: 012

-- Syslog Configurations
CREATE TABLE IF NOT EXISTS syslog_configs (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    server VARCHAR(255) NOT NULL,
    port INTEGER DEFAULT 514,
    protocol VARCHAR(10) DEFAULT 'udp',
    facility INTEGER DEFAULT 16,
    severity VARCHAR(20) DEFAULT 'info',
    format VARCHAR(50) DEFAULT 'rfc5424',
    tls_enabled BOOLEAN DEFAULT false,
    tls_cert VARCHAR(500),
    tls_key VARCHAR(500),
    ca_cert VARCHAR(500),
    template_id INTEGER,
    filter JSONB DEFAULT '{}',
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Syslog Templates
CREATE TABLE IF NOT EXISTS syslog_templates (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    template TEXT NOT NULL,
    fields JSONB DEFAULT '[]',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Syslog Logs
CREATE TABLE IF NOT EXISTS syslog_logs (
    id SERIAL PRIMARY KEY,
    config_id INTEGER REFERENCES syslog_configs(id),
    message TEXT,
    status VARCHAR(50),
    error TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_syslog_configs_tenant_id ON syslog_configs(tenant_id);
CREATE INDEX IF NOT EXISTS idx_syslog_logs_created_at ON syslog_logs(created_at);

-- Insert default templates
INSERT INTO syslog_templates (name, description, template, fields) VALUES
('default', 'Default syslog template', '<${PRI}>${VERSION} ${TIMESTAMP} ${HOSTNAME} ${APP_NAME} ${PROCID} ${MSGID} ${STRUCTURED_DATA} ${MSG}', '["PRI","VERSION","TIMESTAMP","HOSTNAME","APP_NAME","PROCID","MSGID","STRUCTURED_DATA","MSG"]'),
('cef', 'Common Event Format', 'CEF:0|HiTechCloud|vCWAF|1.0|${EVENT_ID}|${EVENT_NAME}|${SEVERITY}|${EXTENSIONS}', '["EVENT_ID","EVENT_NAME","SEVERITY","EXTENSIONS"]'),
('leef', 'Log Event Extended Format', 'LEEF:2.0|HiTechCloud|vCWAF|1.0|${EVENT_NAME}|${EXTENSIONS}', '["EVENT_NAME","EXTENSIONS"]')
ON CONFLICT DO NOTHING;
