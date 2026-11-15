package services

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// APISecurityService handles API security operations
type APISecurityService struct {
	db *sqlx.DB
}

// NewAPISecurityService creates a new APISecurityService
func NewAPISecurityService(db *sqlx.DB) *APISecurityService {
	return &APISecurityService{db: db}
}

// CreateDefinition creates a new API definition
func (s *APISecurityService) CreateDefinition(def *models.APIDefinition) error {
	query := `
		INSERT INTO api_definitions (site_id, tenant_id, name, description, schema, version, base_path, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		def.SiteID,
		def.TenantID,
		def.Name,
		def.Description,
		def.Schema,
		def.Version,
		def.BasePath,
		def.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&def.ID)

	return err
}

// GetDefinitionByID gets an API definition by ID
func (s *APISecurityService) GetDefinitionByID(id int64) (*models.APIDefinition, error) {
	def := &models.APIDefinition{}
	query := `SELECT * FROM api_definitions WHERE id = $1`
	err := s.db.Get(def, query, id)
	return def, err
}

// ListDefinitions lists all API definitions
func (s *APISecurityService) ListDefinitions(tenantID int64) ([]models.APIDefinition, error) {
	var defs []models.APIDefinition
	query := `SELECT * FROM api_definitions WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&defs, query, tenantID)
	return defs, err
}

// UpdateDefinition updates an API definition
func (s *APISecurityService) UpdateDefinition(def *models.APIDefinition) error {
	query := `
		UPDATE api_definitions
		SET name = $1, description = $2, schema = $3, version = $4, base_path = $5, enabled = $6, updated_at = $7
		WHERE id = $8
	`

	_, err := s.db.Exec(query,
		def.Name,
		def.Description,
		def.Schema,
		def.Version,
		def.BasePath,
		def.Enabled,
		time.Now(),
		def.ID,
	)

	return err
}

// DeleteDefinition deletes an API definition
func (s *APISecurityService) DeleteDefinition(id int64) error {
	query := `DELETE FROM api_definitions WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// CreateKey creates a new API key
func (s *APISecurityService) CreateKey(key *models.APIKey) error {
	query := `
		INSERT INTO api_keys (site_id, tenant_id, name, key_hash, key_prefix, permissions, rate_limit, expires_at, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		key.SiteID,
		key.TenantID,
		key.Name,
		key.KeyHash,
		key.KeyPrefix,
		key.Permissions,
		key.RateLimit,
		key.ExpiresAt,
		key.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&key.ID)

	return err
}

// ListKeys lists all API keys
func (s *APISecurityService) ListKeys(tenantID int64) ([]models.APIKey, error) {
	var keys []models.APIKey
	query := `SELECT * FROM api_keys WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&keys, query, tenantID)
	return keys, err
}

// DeleteKey deletes an API key
func (s *APISecurityService) DeleteKey(id int64) error {
	query := `DELETE FROM api_keys WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// ValidateKey validates an API key
func (s *APISecurityService) ValidateKey(keyHash string) (*models.APIKey, error) {
	key := &models.APIKey{}
	query := `SELECT * FROM api_keys WHERE key_hash = $1 AND enabled = true`
	err := s.db.Get(key, query, keyHash)
	if err != nil {
		return nil, err
	}

	// Check expiration
	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now()) {
		return nil, ErrKeyExpired
	}

	// Update last used
	query = `UPDATE api_keys SET last_used_at = $1 WHERE id = $2`
	s.db.Exec(query, time.Now(), key.ID)

	return key, nil
}

// ValidateRequest validates an API request against the definition
func (s *APISecurityService) ValidateRequest(defID int64, method, path string, body []byte) (bool, string, error) {
	def, err := s.GetDefinitionByID(defID)
	if err != nil {
		return false, "", err
	}

	// TODO: Implement actual schema validation
	// For now, just check if the definition exists and is enabled
	if !def.Enabled {
		return false, "API definition is disabled", nil
	}

	return true, "", nil
}

// LogRequest logs an API request
func (s *APISecurityService) LogRequest(keyID, siteID int64, method, path string, statusCode, responseTime int, ip, userAgent string) error {
	query := `
		INSERT INTO api_request_logs (api_key_id, site_id, method, path, status_code, response_time, ip, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := s.db.Exec(query, keyID, siteID, method, path, statusCode, responseTime, ip, userAgent, time.Now())
	return err
}

// GetRequestAnalytics gets API request analytics
func (s *APISecurityService) GetRequestAnalytics(siteID int64, days int) (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total requests
	var totalRequests int
	query := `SELECT COUNT(*) FROM api_request_logs WHERE site_id = $1 AND created_at >= $2`
	s.db.Get(&totalRequests, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["total_requests"] = totalRequests

	// Requests by method
	var byMethod []struct {
		Method string `db:"method"`
		Count  int    `db:"count"`
	}
	query = `SELECT method, COUNT(*) as count FROM api_request_logs WHERE site_id = $1 AND created_at >= $2 GROUP BY method`
	s.db.Select(&byMethod, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["by_method"] = byMethod

	// Average response time
	var avgResponseTime float64
	query = `SELECT COALESCE(AVG(response_time), 0) FROM api_request_logs WHERE site_id = $1 AND created_at >= $2`
	s.db.Get(&avgResponseTime, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["avg_response_time"] = avgResponseTime

	return analytics, nil
}

// Errors
var (
	ErrKeyExpired = fmt.Errorf("API key has expired")
)
