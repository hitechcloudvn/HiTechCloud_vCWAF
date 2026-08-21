-- IP Reputation Migration
-- Version: 007

-- IP Reputation
CREATE TABLE IF NOT EXISTS ip_reputation (
    id SERIAL PRIMARY KEY,
    ip INET NOT NULL,
    score INTEGER DEFAULT 50,
    classification VARCHAR(50),
    sources JSONB DEFAULT '[]',
    country VARCHAR(10),
    asn INTEGER,
    org VARCHAR(255),
    is_proxy BOOLEAN DEFAULT false,
    is_vpn BOOLEAN DEFAULT false,
    is_tor BOOLEAN DEFAULT false,
    is_hosting BOOLEAN DEFAULT false,
    last_updated TIMESTAMP DEFAULT NOW(),
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(ip)
);

-- Reputation Sources
CREATE TABLE IF NOT EXISTS reputation_sources (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50),
    url VARCHAR(500),
    api_key VARCHAR(500),
    weight INTEGER DEFAULT 1,
    schedule VARCHAR(100),
    last_sync TIMESTAMP,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Reputation History
CREATE TABLE IF NOT EXISTS reputation_history (
    id SERIAL PRIMARY KEY,
    ip INET NOT NULL,
    score INTEGER,
    source VARCHAR(255),
    details JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_ip_reputation_ip ON ip_reputation(ip);
CREATE INDEX IF NOT EXISTS idx_ip_reputation_score ON ip_reputation(score);
CREATE INDEX IF NOT EXISTS idx_ip_reputation_country ON ip_reputation(country);
CREATE INDEX IF NOT EXISTS idx_ip_reputation_asn ON ip_reputation(asn);
CREATE INDEX IF NOT EXISTS idx_reputation_history_ip ON reputation_history(ip);
CREATE INDEX IF NOT EXISTS idx_reputation_history_created_at ON reputation_history(created_at);
