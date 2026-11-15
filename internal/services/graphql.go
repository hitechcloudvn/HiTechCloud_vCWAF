package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// GraphQLSecurityService handles GraphQL security operations
type GraphQLSecurityService struct {
	db *sqlx.DB
}

// NewGraphQLSecurityService creates a new GraphQLSecurityService
func NewGraphQLSecurityService(db *sqlx.DB) *GraphQLSecurityService {
	return &GraphQLSecurityService{db: db}
}

// CreateConfig creates a new GraphQL configuration
func (s *GraphQLSecurityService) CreateConfig(config *models.GraphQLConfig) error {
	query := `
		INSERT INTO graphql_configs (site_id, tenant_id, name, endpoint, max_depth, max_complexity, max_aliases, max_batch_queries, introspection_enabled, field_access_rules, rate_limit_per_query, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		config.SiteID,
		config.TenantID,
		config.Name,
		config.Endpoint,
		config.MaxDepth,
		config.MaxComplexity,
		config.MaxAliases,
		config.MaxBatchQueries,
		config.IntrospectionEnabled,
		config.FieldAccessRules,
		config.RateLimitPerQuery,
		config.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&config.ID)

	return err
}

// GetConfigByID gets a GraphQL configuration by ID
func (s *GraphQLSecurityService) GetConfigByID(id int64) (*models.GraphQLConfig, error) {
	config := &models.GraphQLConfig{}
	query := `SELECT * FROM graphql_configs WHERE id = $1`
	err := s.db.Get(config, query, id)
	return config, err
}

// ListConfigs lists all GraphQL configurations
func (s *GraphQLSecurityService) ListConfigs(tenantID int64) ([]models.GraphQLConfig, error) {
	var configs []models.GraphQLConfig
	query := `SELECT * FROM graphql_configs WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&configs, query, tenantID)
	return configs, err
}

// UpdateConfig updates a GraphQL configuration
func (s *GraphQLSecurityService) UpdateConfig(config *models.GraphQLConfig) error {
	query := `
		UPDATE graphql_configs
		SET name = $1, endpoint = $2, max_depth = $3, max_complexity = $4, max_aliases = $5, max_batch_queries = $6, introspection_enabled = $7, field_access_rules = $8, rate_limit_per_query = $9, enabled = $10, updated_at = $11
		WHERE id = $12
	`

	_, err := s.db.Exec(query,
		config.Name,
		config.Endpoint,
		config.MaxDepth,
		config.MaxComplexity,
		config.MaxAliases,
		config.MaxBatchQueries,
		config.IntrospectionEnabled,
		config.FieldAccessRules,
		config.RateLimitPerQuery,
		config.Enabled,
		time.Now(),
		config.ID,
	)

	return err
}

// DeleteConfig deletes a GraphQL configuration
func (s *GraphQLSecurityService) DeleteConfig(id int64) error {
	query := `DELETE FROM graphql_configs WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// AnalyzeQuery analyzes a GraphQL query
func (s *GraphQLSecurityService) AnalyzeQuery(configID int64, query string, variables map[string]interface{}) (map[string]interface{}, error) {
	config, err := s.GetConfigByID(configID)
	if err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	result["config_id"] = configID
	result["query_length"] = len(query)

	// TODO: Implement actual GraphQL query analysis
	// This would involve:
	// 1. Parsing the query
	// 2. Calculating depth
	// 3. Calculating complexity
	// 4. Checking field access rules
	// 5. Checking introspection

	result["depth"] = 1
	result["complexity"] = 1
	result["aliases"] = 0
	result["valid"] = true

	// Log the query
	s.LogQuery(configID, config.SiteID, query, variables, 1, 1, "allowed", "", "")

	return result, nil
}

// LogQuery logs a GraphQL query
func (s *GraphQLSecurityService) LogQuery(configID, siteID int64, query string, variables map[string]interface{}, depth, complexity int, action, ip, userAgent string) error {
	queryStr := `
		INSERT INTO graphql_logs (config_id, site_id, query, variables, depth, complexity, action, ip, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := s.db.Exec(queryStr, configID, siteID, query, variables, depth, complexity, action, ip, userAgent, time.Now())
	return err
}

// GetLogs gets GraphQL logs
func (s *GraphQLSecurityService) GetLogs(configID int64, limit int) ([]map[string]interface{}, error) {
	var logs []map[string]interface{}
	query := `SELECT * FROM graphql_logs WHERE config_id = $1 ORDER BY created_at DESC LIMIT $2`
	rows, err := s.db.Query(query, configID, limit)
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

		log := make(map[string]interface{})
		for i, col := range columns {
			log[col] = values[i]
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// GetAnalytics gets GraphQL analytics
func (s *GraphQLSecurityService) GetAnalytics(configID int64, days int) (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total queries
	var totalQueries int
	query := `SELECT COUNT(*) FROM graphql_logs WHERE config_id = $1 AND created_at >= $2`
	s.db.Get(&totalQueries, query, configID, time.Now().AddDate(0, 0, -days))
	analytics["total_queries"] = totalQueries

	// Queries by action
	var byAction []struct {
		Action string `db:"action"`
		Count  int    `db:"count"`
	}
	query = `SELECT action, COUNT(*) as count FROM graphql_logs WHERE config_id = $1 AND created_at >= $2 GROUP BY action`
	s.db.Select(&byAction, query, configID, time.Now().AddDate(0, 0, -days))
	analytics["by_action"] = byAction

	// Average depth and complexity
	var avgDepth, avgComplexity float64
	query = `SELECT COALESCE(AVG(depth), 0), COALESCE(AVG(complexity), 0) FROM graphql_logs WHERE config_id = $1 AND created_at >= $2`
	s.db.Get(&avgDepth, query, configID, time.Now().AddDate(0, 0, -days))
	analytics["avg_depth"] = avgDepth
	analytics["avg_complexity"] = avgComplexity

	return analytics, nil
}
