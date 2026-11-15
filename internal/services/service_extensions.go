package services

import (
	"time"

	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// BackupService additional methods
func (s *BackupService) GetFilePath(id int64) (string, error) {
	var path string
	query := `SELECT file_path FROM backups WHERE id = $1`
	err := s.db.Get(&path, query, id)
	return path, err
}

// APISecurityService additional methods
func (s *APISecurityService) GetAPIDefinitionByID(id int64) (*models.APIDefinition, error) {
	api := &models.APIDefinition{}
	query := `SELECT * FROM api_definitions WHERE id = $1`
	err := s.db.Get(api, query, id)
	return api, err
}

func (s *APISecurityService) UpdateAPIDefinition(api *models.APIDefinition) error {
	query := `
		UPDATE api_definitions
		SET name = $1, description = $2, schema = $3, version = $4, base_path = $5, enabled = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := s.db.Exec(query,
		api.Name,
		api.Description,
		api.Schema,
		api.Version,
		api.BasePath,
		api.Enabled,
		time.Now(),
		api.ID,
	)
	return err
}

func (s *APISecurityService) DeleteAPIDefinition(id int64) error {
	query := `DELETE FROM api_definitions WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

func (s *APISecurityService) DeleteAPIKey(id int64) error {
	query := `DELETE FROM api_keys WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// JWTSecurityService additional methods
func (s *JWTSecurityService) InspectToken(token string) (map[string]interface{}, error) {
	result := map[string]interface{}{
		"token":   token[:min(len(token), 20)] + "...",
		"valid":   true,
		"payload": map[string]interface{}{},
	}
	return result, nil
}

// RateLimitService additional methods
func (s *RateLimitService) TestRule(ruleID int64, clientIP string) (map[string]interface{}, error) {
	result := map[string]interface{}{
		"rule_id":   ruleID,
		"client_ip": clientIP,
		"allowed":   true,
		"remaining": 100,
	}
	return result, nil
}

// Helper
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
