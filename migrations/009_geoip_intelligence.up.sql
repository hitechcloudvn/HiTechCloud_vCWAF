-- GeoIP Intelligence Migration
-- Version: 009

-- Geo Blocklist
CREATE TABLE IF NOT EXISTS geo_blocklist (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    type VARCHAR(50) NOT NULL,
    value VARCHAR(100) NOT NULL,
    action VARCHAR(50) DEFAULT 'block',
    description TEXT,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ASN Blocklist
CREATE TABLE IF NOT EXISTS asn_blocklist (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    asn INTEGER NOT NULL,
    org VARCHAR(255),
    action VARCHAR(50) DEFAULT 'block',
    description TEXT,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Geo Analytics
CREATE TABLE IF NOT EXISTS geo_analytics (
    id SERIAL PRIMARY KEY,
    site_id INTEGER,
    date DATE NOT NULL,
    country VARCHAR(10),
    region VARCHAR(100),
    city VARCHAR(100),
    asn INTEGER,
    requests INTEGER DEFAULT 0,
    blocked INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_geo_blocklist_tenant_id ON geo_blocklist(tenant_id);
CREATE INDEX IF NOT EXISTS idx_geo_blocklist_type_value ON geo_blocklist(type, value);
CREATE INDEX IF NOT EXISTS idx_asn_blocklist_tenant_id ON asn_blocklist(tenant_id);
CREATE INDEX IF NOT EXISTS idx_asn_blocklist_asn ON asn_blocklist(asn);
CREATE INDEX IF NOT EXISTS idx_geo_analytics_site_date ON geo_analytics(site_id, date);
CREATE INDEX IF NOT EXISTS idx_geo_analytics_country ON geo_analytics(country);
