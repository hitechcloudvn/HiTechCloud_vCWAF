package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// GatewayService handles API Gateway operations
type GatewayService struct {
	db *sqlx.DB
}

// NewGatewayService creates a new GatewayService
func NewGatewayService(db *sqlx.DB) *GatewayService {
	return &GatewayService{db: db}
}

// CreateRoute creates a new gateway route
func (s *GatewayService) CreateRoute(route *models.GatewayRoute) error {
	query := `
		INSERT INTO gateway_routes (tenant_id, name, path, methods, upstream_id, strip_path, preserve_host, protocols, plugins, priority, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		route.TenantID,
		route.Name,
		route.Path,
		route.Methods,
		route.UpstreamID,
		route.StripPath,
		route.PreserveHost,
		route.Protocols,
		route.Plugins,
		route.Priority,
		route.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&route.ID)

	return err
}

// GetRouteByID gets a gateway route by ID
func (s *GatewayService) GetRouteByID(id int64) (*models.GatewayRoute, error) {
	route := &models.GatewayRoute{}
	query := `SELECT * FROM gateway_routes WHERE id = $1`
	err := s.db.Get(route, query, id)
	return route, err
}

// ListRoutes lists all gateway routes
func (s *GatewayService) ListRoutes(tenantID int64) ([]models.GatewayRoute, error) {
	var routes []models.GatewayRoute
	query := `SELECT * FROM gateway_routes WHERE tenant_id = $1 ORDER BY priority DESC, created_at DESC`
	err := s.db.Select(&routes, query, tenantID)
	return routes, err
}

// UpdateRoute updates a gateway route
func (s *GatewayService) UpdateRoute(route *models.GatewayRoute) error {
	query := `
		UPDATE gateway_routes
		SET name = $1, path = $2, methods = $3, upstream_id = $4, strip_path = $5, preserve_host = $6, protocols = $7, plugins = $8, priority = $9, enabled = $10, updated_at = $11
		WHERE id = $12
	`

	_, err := s.db.Exec(query,
		route.Name,
		route.Path,
		route.Methods,
		route.UpstreamID,
		route.StripPath,
		route.PreserveHost,
		route.Protocols,
		route.Plugins,
		route.Priority,
		route.Enabled,
		time.Now(),
		route.ID,
	)

	return err
}

// DeleteRoute deletes a gateway route
func (s *GatewayService) DeleteRoute(id int64) error {
	query := `DELETE FROM gateway_routes WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// CreateConsumer creates a new gateway consumer
func (s *GatewayService) CreateConsumer(consumer *models.GatewayConsumer) error {
	query := `
		INSERT INTO gateway_consumers (tenant_id, username, custom_id, credentials, metadata, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		consumer.TenantID,
		consumer.Username,
		consumer.CustomID,
		consumer.Credentials,
		consumer.Metadata,
		consumer.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&consumer.ID)

	return err
}

// ListConsumers lists all gateway consumers
func (s *GatewayService) ListConsumers(tenantID int64) ([]models.GatewayConsumer, error) {
	var consumers []models.GatewayConsumer
	query := `SELECT * FROM gateway_consumers WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&consumers, query, tenantID)
	return consumers, err
}

// CreatePlugin creates a new gateway plugin
func (s *GatewayService) CreatePlugin(plugin *models.GatewayPlugin) error {
	query := `
		INSERT INTO gateway_plugins (tenant_id, name, route_id, consumer_id, config, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		plugin.TenantID,
		plugin.Name,
		plugin.RouteID,
		plugin.ConsumerID,
		plugin.Config,
		plugin.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&plugin.ID)

	return err
}

// ListPlugins lists all gateway plugins
func (s *GatewayService) ListPlugins(tenantID int64) ([]models.GatewayPlugin, error) {
	var plugins []models.GatewayPlugin
	query := `SELECT * FROM gateway_plugins WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&plugins, query, tenantID)
	return plugins, err
}

// GetAnalytics gets gateway analytics
func (s *GatewayService) GetAnalytics(tenantID int64, days int) (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total routes
	var totalRoutes int
	query := `SELECT COUNT(*) FROM gateway_routes WHERE tenant_id = $1`
	s.db.Get(&totalRoutes, query, tenantID)
	analytics["total_routes"] = totalRoutes

	// Total consumers
	var totalConsumers int
	query = `SELECT COUNT(*) FROM gateway_consumers WHERE tenant_id = $1`
	s.db.Get(&totalConsumers, query, tenantID)
	analytics["total_consumers"] = totalConsumers

	// Total plugins
	var totalPlugins int
	query = `SELECT COUNT(*) FROM gateway_plugins WHERE tenant_id = $1`
	s.db.Get(&totalPlugins, query, tenantID)
	analytics["total_plugins"] = totalPlugins

	// Request analytics
	var totalRequests int
	query = `SELECT COALESCE(SUM(requests), 0) FROM gateway_analytics WHERE date >= $1`
	s.db.Get(&totalRequests, query, time.Now().AddDate(0, 0, -days))
	analytics["total_requests"] = totalRequests

	// Average latency
	var avgLatency float64
	query = `SELECT COALESCE(AVG(avg_latency), 0) FROM gateway_analytics WHERE date >= $1`
	s.db.Get(&avgLatency, query, time.Now().AddDate(0, 0, -days))
	analytics["avg_latency"] = avgLatency

	return analytics, nil
}

// CreateUpstream creates a new gateway upstream
func (s *GatewayService) CreateUpstream(upstream *models.GatewayUpstream) error {
	query := `
		INSERT INTO gateway_upstreams (tenant_id, name, algorithm, health_check, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		upstream.TenantID,
		upstream.Name,
		upstream.Algorithm,
		upstream.HealthCheck,
		time.Now(),
		time.Now(),
	).Scan(&upstream.ID)

	return err
}

// AddTarget adds a target to an upstream
func (s *GatewayService) AddTarget(upstreamID int64, target string, weight int) error {
	query := `
		INSERT INTO gateway_targets (upstream_id, target, weight, health, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	_, err := s.db.Exec(query, upstreamID, target, weight, "healthy", time.Now(), time.Now())
	return err
}

// ListTargets lists all targets for an upstream
func (s *GatewayService) ListTargets(upstreamID int64) ([]models.GatewayTarget, error) {
	var targets []models.GatewayTarget
	query := `SELECT * FROM gateway_targets WHERE upstream_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&targets, query, upstreamID)
	return targets, err
}
