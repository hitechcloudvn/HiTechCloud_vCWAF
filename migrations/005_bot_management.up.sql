-- Bot Management Migration
-- Version: 005

-- Bot Rules
CREATE TABLE IF NOT EXISTS bot_rules (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    conditions JSONB NOT NULL,
    action VARCHAR(50) DEFAULT 'challenge',
    score INTEGER DEFAULT 0,
    priority INTEGER DEFAULT 0,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Bot Fingerprints
CREATE TABLE IF NOT EXISTS bot_fingerprints (
    id SERIAL PRIMARY KEY,
    fingerprint VARCHAR(255) NOT NULL,
    ip INET,
    user_agent TEXT,
    headers JSONB DEFAULT '{}',
    score INTEGER DEFAULT 50,
    classification VARCHAR(50),
    last_seen TIMESTAMP,
    request_count INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Bot Allowlist
CREATE TABLE IF NOT EXISTS bot_allowlist (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    tenant_id INTEGER REFERENCES tenants(id),
    type VARCHAR(50) NOT NULL,
    value VARCHAR(500) NOT NULL,
    description TEXT,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Bot Analytics
CREATE TABLE IF NOT EXISTS bot_analytics (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    date DATE NOT NULL,
    total_requests INTEGER DEFAULT 0,
    bot_requests INTEGER DEFAULT 0,
    human_requests INTEGER DEFAULT 0,
    challenged INTEGER DEFAULT 0,
    blocked INTEGER DEFAULT 0,
    passed INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_bot_rules_site_id ON bot_rules(site_id);
CREATE INDEX IF NOT EXISTS idx_bot_rules_tenant_id ON bot_rules(tenant_id);
CREATE INDEX IF NOT EXISTS idx_bot_fingerprints_fingerprint ON bot_fingerprints(fingerprint);
CREATE INDEX IF NOT EXISTS idx_bot_fingerprints_ip ON bot_fingerprints(ip);
CREATE INDEX IF NOT EXISTS idx_bot_allowlist_site_id ON bot_allowlist(site_id);
CREATE INDEX IF NOT EXISTS idx_bot_analytics_site_date ON bot_analytics(site_id, date);
