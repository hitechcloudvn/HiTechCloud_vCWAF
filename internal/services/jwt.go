package services

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// JWTSecurityService handles JWT security operations
type JWTSecurityService struct {
	db *sqlx.DB
}

// NewJWTSecurityService creates a new JWTSecurityService
func NewJWTSecurityService(db *sqlx.DB) *JWTSecurityService {
	return &JWTSecurityService{db: db}
}

// CreateConfig creates a new JWT configuration
func (s *JWTSecurityService) CreateConfig(config *models.JWTConfig) error {
	query := `
		INSERT INTO jwt_configs (site_id, tenant_id, name, issuer, audience, secret, public_key, algorithm, expiration, refresh_enabled, refresh_expiration, claims_mapping, required_claims, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		config.SiteID,
		config.TenantID,
		config.Name,
		config.Issuer,
		config.Audience,
		config.Secret,
		config.PublicKey,
		config.Algorithm,
		config.Expiration,
		config.RefreshEnabled,
		config.RefreshExpiration,
		config.ClaimsMapping,
		config.RequiredClaims,
		config.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&config.ID)

	return err
}

// GetConfigByID gets a JWT configuration by ID
func (s *JWTSecurityService) GetConfigByID(id int64) (*models.JWTConfig, error) {
	config := &models.JWTConfig{}
	query := `SELECT * FROM jwt_configs WHERE id = $1`
	err := s.db.Get(config, query, id)
	return config, err
}

// ListConfigs lists all JWT configurations
func (s *JWTSecurityService) ListConfigs(tenantID int64) ([]models.JWTConfig, error) {
	var configs []models.JWTConfig
	query := `SELECT * FROM jwt_configs WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&configs, query, tenantID)
	return configs, err
}

// UpdateConfig updates a JWT configuration
func (s *JWTSecurityService) UpdateConfig(config *models.JWTConfig) error {
	query := `
		UPDATE jwt_configs
		SET name = $1, issuer = $2, audience = $3, secret = $4, public_key = $5, algorithm = $6, expiration = $7, refresh_enabled = $8, refresh_expiration = $9, claims_mapping = $10, required_claims = $11, enabled = $12, updated_at = $13
		WHERE id = $14
	`

	_, err := s.db.Exec(query,
		config.Name,
		config.Issuer,
		config.Audience,
		config.Secret,
		config.PublicKey,
		config.Algorithm,
		config.Expiration,
		config.RefreshEnabled,
		config.RefreshExpiration,
		config.ClaimsMapping,
		config.RequiredClaims,
		config.Enabled,
		time.Now(),
		config.ID,
	)

	return err
}

// DeleteConfig deletes a JWT configuration
func (s *JWTSecurityService) DeleteConfig(id int64) error {
	query := `DELETE FROM jwt_configs WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// RevokeJWT revokes a JWT by JTI
func (s *JWTSecurityService) RevokeJWT(jti string, expiresAt time.Time, reason string) error {
	query := `
		INSERT INTO revoked_jwts (jti, revoked_at, expires_at, reason)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (jti) DO NOTHING
	`

	_, err := s.db.Exec(query, jti, time.Now(), expiresAt, reason)
	return err
}

// IsRevoked checks if a JWT is revoked
func (s *JWTSecurityService) IsRevoked(jti string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM revoked_jwts WHERE jti = $1 AND expires_at > $2`
	err := s.db.Get(&count, query, jti, time.Now())
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListRevokedJWTs lists all revoked JWTs
func (s *JWTSecurityService) ListRevokedJWTs(page, pageSize int) ([]models.RevokedJWT, int, error) {
	var jwts []models.RevokedJWT
	var total int

	countQuery := `SELECT COUNT(*) FROM revoked_jwts WHERE expires_at > $1`
	s.db.Get(&total, countQuery, time.Now())

	offset := (page - 1) * pageSize
	query := `SELECT * FROM revoked_jwts WHERE expires_at > $1 ORDER BY revoked_at DESC LIMIT $2 OFFSET $3`
	err := s.db.Select(&jwts, query, time.Now(), pageSize, offset)

	return jwts, total, err
}

// ValidateJWT validates a JWT token
func (s *JWTSecurityService) ValidateJWT(tokenString string, configID int64) (bool, map[string]interface{}, error) {
	config, err := s.GetConfigByID(configID)
	if err != nil {
		return false, nil, err
	}

	if !config.Enabled {
		return false, nil, fmt.Errorf("JWT config is disabled")
	}

	// TODO: Implement actual JWT validation
	// This would involve:
	// 1. Parsing the JWT
	// 2. Verifying signature
	// 3. Checking expiration
	// 4. Checking revocation
	// 5. Validating claims

	return true, map[string]interface{}{"valid": true}, nil
}

// InspectJWT inspects a JWT token
func (s *JWTSecurityService) InspectJWT(tokenString string) (map[string]interface{}, error) {
	// TODO: Implement JWT inspection
	// This would parse the JWT and return its claims
	return map[string]interface{}{
		"header":  map[string]interface{}{},
		"payload": map[string]interface{}{},
	}, nil
}

// LogAudit logs a JWT audit event
func (s *JWTSecurityService) LogAudit(jti, action, ip, userAgent string, details map[string]interface{}) error {
	query := `
		INSERT INTO jwt_audit_log (jti, action, ip, user_agent, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := s.db.Exec(query, jti, action, ip, userAgent, details, time.Now())
	return err
}
