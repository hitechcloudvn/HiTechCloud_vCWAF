-- Rate Limiting Migration
-- Version: 006

-- Rate Limit Rules
CREATE TABLE IF NOT EXISTS rate_limit_rules (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL DEFAULT 'ip',
    algorithm VARCHAR(50) NOT NULL DEFAULT 'sliding_window',
    limit_value INTEGER NOT NULL,
    window_seconds INTEGER NOT NULL,
    burst_limit INTEGER,
    burst_window INTEGER,
    path_pattern VARCHAR(500),
    method VARCHAR(10),
    match_type VARCHAR(50) DEFAULT 'prefix',
    response_code INTEGER DEFAULT 429,
    response_body TEXT,
    headers JSONB DEFAULT '{}',
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Rate Limit Counters
CREATE TABLE IF NOT EXISTS rate_limit_counters (
    id SERIAL PRIMARY KEY,
    rule_id INTEGER REFERENCES rate_limit_rules(id) ON DELETE CASCADE,
    key VARCHAR(500) NOT NULL,
    counter INTEGER DEFAULT 0,
    window_start TIMESTAMP,
    window_end TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Rate Limit Logs
CREATE TABLE IF NOT EXISTS rate_limit_logs (
    id SERIAL PRIMARY KEY,
    rule_id INTEGER REFERENCES rate_limit_rules(id),
    site_id INTEGER,
    key VARCHAR(500),
    ip INET,
    path VARCHAR(500),
    action VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_rate_limit_rules_site_id ON rate_limit_rules(site_id);
CREATE INDEX IF NOT EXISTS idx_rate_limit_rules_tenant_id ON rate_limit_rules(tenant_id);
CREATE INDEX IF NOT EXISTS idx_rate_limit_counters_rule_key ON rate_limit_counters(rule_id, key);
CREATE INDEX IF NOT EXISTS idx_rate_limit_counters_window ON rate_limit_counters(window_start, window_end);
CREATE INDEX IF NOT EXISTS idx_rate_limit_logs_created_at ON rate_limit_logs(created_at);
