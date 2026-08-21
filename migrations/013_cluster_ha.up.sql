-- Cluster / HA Migration
-- Version: 013

-- Cluster Nodes
CREATE TABLE IF NOT EXISTS cluster_nodes (
    id SERIAL PRIMARY KEY,
    node_id VARCHAR(100) UNIQUE NOT NULL,
    name VARCHAR(255),
    host VARCHAR(255) NOT NULL,
    port INTEGER DEFAULT 8443,
    role VARCHAR(50) DEFAULT 'worker',
    status VARCHAR(50) DEFAULT 'unknown',
    last_heartbeat TIMESTAMP,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Cluster Configuration Sync
CREATE TABLE IF NOT EXISTS cluster_sync_log (
    id SERIAL PRIMARY KEY,
    source_node VARCHAR(100),
    target_node VARCHAR(100),
    sync_type VARCHAR(50),
    status VARCHAR(50),
    details JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW()
);

-- Cluster Health
CREATE TABLE IF NOT EXISTS cluster_health (
    id SERIAL PRIMARY KEY,
    node_id VARCHAR(100),
    cpu_usage FLOAT,
    memory_usage FLOAT,
    disk_usage FLOAT,
    active_connections INTEGER,
    qps FLOAT,
    latency_ms FLOAT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_cluster_nodes_status ON cluster_nodes(status);
CREATE INDEX IF NOT EXISTS idx_cluster_nodes_role ON cluster_nodes(role);
CREATE INDEX IF NOT EXISTS idx_cluster_sync_log_created_at ON cluster_sync_log(created_at);
CREATE INDEX IF NOT EXISTS idx_cluster_health_node_id ON cluster_health(node_id);
CREATE INDEX IF NOT EXISTS idx_cluster_health_created_at ON cluster_health(created_at);
