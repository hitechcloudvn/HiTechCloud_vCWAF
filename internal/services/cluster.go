package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// ClusterService handles cluster operations
type ClusterService struct {
	db *sqlx.DB
}

// NewClusterService creates a new ClusterService
func NewClusterService(db *sqlx.DB) *ClusterService {
	return &ClusterService{db: db}
}

// AddNode adds a new cluster node
func (s *ClusterService) AddNode(node *models.ClusterNode) error {
	query := `
		INSERT INTO cluster_nodes (node_id, name, host, port, role, status, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		node.NodeID,
		node.Name,
		node.Host,
		node.Port,
		node.Role,
		node.Status,
		node.Metadata,
		time.Now(),
		time.Now(),
	).Scan(&node.ID)

	return err
}

// GetNodeByID gets a cluster node by ID
func (s *ClusterService) GetNodeByID(id int64) (*models.ClusterNode, error) {
	node := &models.ClusterNode{}
	query := `SELECT * FROM cluster_nodes WHERE id = $1`
	err := s.db.Get(node, query, id)
	return node, err
}

// GetNodeByNodeID gets a cluster node by node ID
func (s *ClusterService) GetNodeByNodeID(nodeID string) (*models.ClusterNode, error) {
	node := &models.ClusterNode{}
	query := `SELECT * FROM cluster_nodes WHERE node_id = $1`
	err := s.db.Get(node, query, nodeID)
	return node, err
}

// ListNodes lists all cluster nodes
func (s *ClusterService) ListNodes() ([]models.ClusterNode, error) {
	var nodes []models.ClusterNode
	query := `SELECT * FROM cluster_nodes ORDER BY created_at DESC`
	err := s.db.Select(&nodes, query)
	return nodes, err
}

// RemoveNode removes a cluster node
func (s *ClusterService) RemoveNode(id int64) error {
	query := `DELETE FROM cluster_nodes WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// UpdateNodeStatus updates a cluster node status
func (s *ClusterService) UpdateNodeStatus(nodeID, status string) error {
	query := `UPDATE cluster_nodes SET status = $1, last_heartbeat = $2, updated_at = $3 WHERE node_id = $4`
	_, err := s.db.Exec(query, status, time.Now(), time.Now(), nodeID)
	return err
}

// GetClusterHealth gets cluster health information
func (s *ClusterService) GetClusterHealth() (map[string]interface{}, error) {
	health := make(map[string]interface{})

	// Total nodes
	var totalNodes int
	query := `SELECT COUNT(*) FROM cluster_nodes`
	s.db.Get(&totalNodes, query)
	health["total_nodes"] = totalNodes

	// Online nodes
	var onlineNodes int
	query = `SELECT COUNT(*) FROM cluster_nodes WHERE status = 'online' AND last_heartbeat > $1`
	s.db.Get(&onlineNodes, query, time.Now().Add(-30*time.Second))
	health["online_nodes"] = onlineNodes

	// Offline nodes
	health["offline_nodes"] = totalNodes - onlineNodes

	// Nodes by role
	var byRole []struct {
		Role  string `db:"role"`
		Count int    `db:"count"`
	}
	query = `SELECT role, COUNT(*) as count FROM cluster_nodes GROUP BY role`
	s.db.Select(&byRole, query)
	health["by_role"] = byRole

	// Nodes by status
	var byStatus []struct {
		Status string `db:"status"`
		Count  int    `db:"count"`
	}
	query = `SELECT status, COUNT(*) as count FROM cluster_nodes GROUP BY status`
	s.db.Select(&byStatus, query)
	health["by_status"] = byStatus

	return health, nil
}

// ForceSync forces a cluster sync
func (s *ClusterService) ForceSync() error {
	nodes, err := s.ListNodes()
	if err != nil {
		return err
	}

	for _, node := range nodes {
		if node.Status == "online" {
			go s.syncNode(node)
		}
	}

	return nil
}

// GetClusterStatus gets cluster status
func (s *ClusterService) GetClusterStatus() (map[string]interface{}, error) {
	status := make(map[string]interface{})

	nodes, err := s.ListNodes()
	if err != nil {
		return nil, err
	}

	status["nodes"] = nodes
	status["total_nodes"] = len(nodes)

	var onlineCount int
	for _, node := range nodes {
		if node.Status == "online" {
			onlineCount++
		}
	}
	status["online_nodes"] = onlineCount

	return status, nil
}

// AddHealthRecord adds a health record for a node
func (s *ClusterService) AddHealthRecord(nodeID string, cpuUsage, memoryUsage, diskUsage float64, activeConnections int, qps, latencyMs float64) error {
	query := `
		INSERT INTO cluster_health (node_id, cpu_usage, memory_usage, disk_usage, active_connections, qps, latency_ms, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := s.db.Exec(query, nodeID, cpuUsage, memoryUsage, diskUsage, activeConnections, qps, latencyMs, time.Now())
	return err
}

// GetNodeHealth gets health history for a node
func (s *ClusterService) GetNodeHealth(nodeID string, hours int) ([]map[string]interface{}, error) {
	var health []map[string]interface{}
	query := `SELECT * FROM cluster_health WHERE node_id = $1 AND created_at >= $2 ORDER BY created_at DESC`
	rows, err := s.db.Query(query, nodeID, time.Now().Add(-time.Duration(hours)*time.Hour))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		rows.Scan(valuePtrs...)

		record := make(map[string]interface{})
		for i, col := range columns {
			record[col] = values[i]
		}
		health = append(health, record)
	}

	return health, nil
}

func (s *ClusterService) syncNode(node models.ClusterNode) {
	// TODO: Implement actual node sync
	// This would sync configuration to the node
	query := `
		INSERT INTO cluster_sync_log (source_node, target_node, sync_type, status, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	s.db.Exec(query, "master", node.NodeID, "config", "completed", "{}", time.Now())
}
