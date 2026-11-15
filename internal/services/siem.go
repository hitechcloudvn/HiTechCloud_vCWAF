package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// SIEMService handles SIEM integration operations
type SIEMService struct {
	db *sqlx.DB
}

// NewSIEMService creates a new SIEMService
func NewSIEMService(db *sqlx.DB) *SIEMService {
	return &SIEMService{db: db}
}

// CreateConfig creates a new SIEM configuration
func (s *SIEMService) CreateConfig(config *models.SIEMConfig) error {
	query := `
		INSERT INTO siem_configs (tenant_id, name, type, url, api_key, token, index_name, source_type, format, batch_size, flush_interval, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		config.TenantID,
		config.Name,
		config.Type,
		config.URL,
		config.APIKey,
		config.Token,
		config.IndexName,
		config.SourceType,
		config.Format,
		config.BatchSize,
		config.FlushInterval,
		config.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&config.ID)

	return err
}

// GetConfigByID gets a SIEM configuration by ID
func (s *SIEMService) GetConfigByID(id int64) (*models.SIEMConfig, error) {
	config := &models.SIEMConfig{}
	query := `SELECT * FROM siem_configs WHERE id = $1`
	err := s.db.Get(config, query, id)
	return config, err
}

// ListConfigs lists all SIEM configurations
func (s *SIEMService) ListConfigs(tenantID int64) ([]models.SIEMConfig, error) {
	var configs []models.SIEMConfig
	query := `SELECT * FROM siem_configs WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&configs, query, tenantID)
	return configs, err
}

// UpdateConfig updates a SIEM configuration
func (s *SIEMService) UpdateConfig(config *models.SIEMConfig) error {
	query := `
		UPDATE siem_configs
		SET name = $1, type = $2, url = $3, api_key = $4, token = $5, index_name = $6, source_type = $7, format = $8, batch_size = $9, flush_interval = $10, enabled = $11, updated_at = $12
		WHERE id = $13
	`

	_, err := s.db.Exec(query,
		config.Name,
		config.Type,
		config.URL,
		config.APIKey,
		config.Token,
		config.IndexName,
		config.SourceType,
		config.Format,
		config.BatchSize,
		config.FlushInterval,
		config.Enabled,
		time.Now(),
		config.ID,
	)

	return err
}

// DeleteConfig deletes a SIEM configuration
func (s *SIEMService) DeleteConfig(id int64) error {
	query := `DELETE FROM siem_configs WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// TestConnection tests a SIEM connection
func (s *SIEMService) TestConnection(id int64) error {
	config, err := s.GetConfigByID(id)
	if err != nil {
		return err
	}

	// TODO: Implement actual connection test
	// This would test the connection to the SIEM system
	_ = config

	return nil
}

// SendEvent sends an event to configured SIEM systems
func (s *SIEMService) SendEvent(tenantID int64, eventType string, payload map[string]interface{}) error {
	var configs []models.SIEMConfig
	query := `SELECT * FROM siem_configs WHERE tenant_id = $1 AND enabled = true`
	err := s.db.Select(&configs, query, tenantID)
	if err != nil {
		return err
	}

	for _, config := range configs {
		go s.sendToSIEM(config, eventType, payload)
	}

	return nil
}

// GetLogs gets SIEM logs
func (s *SIEMService) GetLogs(configID int64, limit int) ([]map[string]interface{}, error) {
	var logs []map[string]interface{}
	query := `SELECT * FROM siem_logs WHERE config_id = $1 ORDER BY created_at DESC LIMIT $2`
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

func (s *SIEMService) sendToSIEM(config models.SIEMConfig, eventType string, payload map[string]interface{}) {
	// TODO: Implement actual SIEM integration
	// This would send events to the configured SIEM system
	// For now, just log the event
	log := map[string]interface{}{
		"config_id":  config.ID,
		"event_type": eventType,
		"payload":    payload,
		"status":     "sent",
	}

	query := `
		INSERT INTO siem_logs (config_id, event_type, payload, status, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	s.db.Exec(query, config.ID, eventType, payload, "sent", time.Now())

	_ = log
}
