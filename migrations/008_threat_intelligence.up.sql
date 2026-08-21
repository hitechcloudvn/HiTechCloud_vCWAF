-- Threat Intelligence Migration
-- Version: 008

-- Threat Feeds
CREATE TABLE IF NOT EXISTS threat_feeds (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL,
    url VARCHAR(500),
    api_key VARCHAR(500),
    format VARCHAR(50),
    schedule VARCHAR(100),
    last_sync TIMESTAMP,
    last_sync_status VARCHAR(50),
    ioc_count INTEGER DEFAULT 0,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Threat IOCs (Indicators of Compromise)
CREATE TABLE IF NOT EXISTS threat_iocs (
    id SERIAL PRIMARY KEY,
    feed_id INTEGER REFERENCES threat_feeds(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    value VARCHAR(500) NOT NULL,
    severity VARCHAR(20) DEFAULT 'medium',
    confidence INTEGER DEFAULT 50,
    tags JSONB DEFAULT '[]',
    first_seen TIMESTAMP,
    last_seen TIMESTAMP,
    expires_at TIMESTAMP,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Threat Alerts
CREATE TABLE IF NOT EXISTS threat_alerts (
    id SERIAL PRIMARY KEY,
    ioc_id INTEGER REFERENCES threat_iocs(id),
    site_id INTEGER,
    ip INET,
    path VARCHAR(500),
    action VARCHAR(50),
    details JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_threat_feeds_type ON threat_feeds(type);
CREATE INDEX IF NOT EXISTS idx_threat_iocs_feed_id ON threat_iocs(feed_id);
CREATE INDEX IF NOT EXISTS idx_threat_iocs_type_value ON threat_iocs(type, value);
CREATE INDEX IF NOT EXISTS idx_threat_iocs_severity ON threat_iocs(severity);
CREATE INDEX IF NOT EXISTS idx_threat_alerts_created_at ON threat_alerts(created_at);
