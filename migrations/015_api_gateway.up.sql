-- API Gateway Migration
-- Version: 015

-- Gateway Routes
CREATE TABLE IF NOT EXISTS gateway_routes (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    path VARCHAR(500) NOT NULL,
    methods JSONB DEFAULT '["GET","POST","PUT","DELETE"]',
    upstream_id INTEGER,
    strip_path BOOLEAN DEFAULT false,
    preserve_host BOOLEAN DEFAULT true,
    protocols JSONB DEFAULT '["http","https"]',
    plugins JSONB DEFAULT '{}',
    priority INTEGER DEFAULT 0,
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Gateway Upstreams
CREATE TABLE IF NOT EXISTS gateway_upstreams (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    algorithm VARCHAR(50) DEFAULT 'round-robin',
    health_check JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Gateway Targets
CREATE TABLE IF NOT EXISTS gateway_targets (
    id SERIAL PRIMARY KEY,
    upstream_id INTEGER REFERENCES gateway_upstreams(id) ON DELETE CASCADE,
    target VARCHAR(255) NOT NULL,
    weight INTEGER DEFAULT 100,
    health VARCHAR(50) DEFAULT 'healthy',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Gateway Consumers
CREATE TABLE IF NOT EXISTS gateway_consumers (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    username VARCHAR(255) UNIQUE NOT NULL,
    custom_id VARCHAR(255),
    credentials JSONB DEFAULT '{}',
    metadata JSONB DEFAULT '{}',
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Gateway Plugins
CREATE TABLE IF NOT EXISTS gateway_plugins (
    id SERIAL PRIMARY KEY,
    tenant_id INTEGER REFERENCES tenants(id),
    name VARCHAR(255) NOT NULL,
    route_id INTEGER REFERENCES gateway_routes(id),
    consumer_id INTEGER REFERENCES gateway_consumers(id),
    config JSONB DEFAULT '{}',
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Gateway Analytics
CREATE TABLE IF NOT EXISTS gateway_analytics (
    id SERIAL PRIMARY KEY,
    route_id INTEGER,
    date DATE NOT NULL,
    hour INTEGER,
    requests INTEGER DEFAULT 0,
    errors INTEGER DEFAULT 0,
    avg_latency FLOAT,
    p95_latency FLOAT,
    p99_latency FLOAT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_gateway_routes_tenant_id ON gateway_routes(tenant_id);
CREATE INDEX IF NOT EXISTS idx_gateway_routes_path ON gateway_routes(path);
CREATE INDEX IF NOT EXISTS idx_gateway_upstreams_tenant_id ON gateway_upstreams(tenant_id);
CREATE INDEX IF NOT EXISTS idx_gateway_targets_upstream_id ON gateway_targets(upstream_id);
CREATE INDEX IF NOT EXISTS idx_gateway_consumers_tenant_id ON gateway_consumers(tenant_id);
CREATE INDEX IF NOT EXISTS idx_gateway_consumers_username ON gateway_consumers(username);
CREATE INDEX IF NOT EXISTS idx_gateway_plugins_route_id ON gateway_plugins(route_id);
CREATE INDEX IF NOT EXISTS idx_gateway_plugins_consumer_id ON gateway_plugins(consumer_id);
CREATE INDEX IF NOT EXISTS idx_gateway_analytics_route_date ON gateway_analytics(route_id, date);
