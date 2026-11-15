package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// SyslogService handles syslog integration operations
type SyslogService struct {
	db *sqlx.DB
}

// NewSyslogService creates a new SyslogService
func NewSyslogService(db *sqlx.DB) *SyslogService {
	return &SyslogService{db: db}
}

// CreateConfig creates a new syslog configuration
func (s *SyslogService) CreateConfig(config *models.SyslogConfig) error {
	query := `
		INSERT INTO syslog_configs (tenant_id, name, server, port, protocol, facility, severity, format, tls_enabled, tls_cert, tls_key, ca_cert, template_id, filter, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		config.TenantID,
		config.Name,
		config.Server,
		config.Port,
		config.Protocol,
		config.Facility,
		config.Severity,
		config.Format,
		config.TLSEnabled,
		config.TLSCert,
		config.TLSKey,
		config.CACert,
		config.TemplateID,
		config.Filter,
		config.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&config.ID)

	return err
}

// GetConfigByID gets a syslog configuration by ID
func (s *SyslogService) GetConfigByID(id int64) (*models.SyslogConfig, error) {
	config := &models.SyslogConfig{}
	query := `SELECT * FROM syslog_configs WHERE id = $1`
	err := s.db.Get(config, query, id)
	return config, err
}

// ListConfigs lists all syslog configurations
func (s *SyslogService) ListConfigs(tenantID int64) ([]models.SyslogConfig, error) {
	var configs []models.SyslogConfig
	query := `SELECT * FROM syslog_configs WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&configs, query, tenantID)
	return configs, err
}

// UpdateConfig updates a syslog configuration
func (s *SyslogService) UpdateConfig(config *models.SyslogConfig) error {
	query := `
		UPDATE syslog_configs
		SET name = $1, server = $2, port = $3, protocol = $4, facility = $5, severity = $6, format = $7, tls_enabled = $8, tls_cert = $9, tls_key = $10, ca_cert = $11, template_id = $12, filter = $13, enabled = $14, updated_at = $15
		WHERE id = $16
	`

	_, err := s.db.Exec(query,
		config.Name,
		config.Server,
		config.Port,
		config.Protocol,
		config.Facility,
		config.Severity,
		config.Format,
		config.TLSEnabled,
		config.TLSCert,
		config.TLSKey,
		config.CACert,
		config.TemplateID,
		config.Filter,
		config.Enabled,
		time.Now(),
		config.ID,
	)

	return err
}

// DeleteConfig deletes a syslog configuration
func (s *SyslogService) DeleteConfig(id int64) error {
	query := `DELETE FROM syslog_configs WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// TestConnection tests a syslog connection
func (s *SyslogService) TestConnection(id int64) error {
	config, err := s.GetConfigByID(id)
	if err != nil {
		return err
	}

	// TODO: Implement actual syslog connection test
	_ = config

	return nil
}

// SendLog sends a log to configured syslog servers
func (s *SyslogService) SendLog(tenantID int64, message string, severity string) error {
	var configs []models.SyslogConfig
	query := `SELECT * FROM syslog_configs WHERE tenant_id = $1 AND enabled = true`
	err := s.db.Select(&configs, query, tenantID)
	if err != nil {
		return err
	}

	for _, config := range configs {
		go s.sendToSyslog(config, message, severity)
	}

	return nil
}

// GetTemplates gets syslog templates
func (s *SyslogService) GetTemplates() ([]models.SyslogTemplate, error) {
	var templates []models.SyslogTemplate
	query := `SELECT * FROM syslog_templates ORDER BY name`
	err := s.db.Select(&templates, query)
	return templates, err
}

// CreateTemplate creates a syslog template
func (s *SyslogService) CreateTemplate(template *models.SyslogTemplate) error {
	query := `
		INSERT INTO syslog_templates (name, description, template, fields, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		template.Name,
		template.Description,
		template.Template,
		template.Fields,
		time.Now(),
		time.Now(),
	).Scan(&template.ID)

	return err
}

func (s *SyslogService) sendToSyslog(config models.SyslogConfig, message, severity string) {
	// TODO: Implement actual syslog sending
	// This would send the message to the configured syslog server
	// For now, just log the message
	log := map[string]interface{}{
		"config_id": config.ID,
		"server":    config.Server,
		"port":      config.Port,
		"message":   message,
		"severity":  severity,
		"status":    "sent",
	}

	query := `
		INSERT INTO syslog_logs (config_id, message, status, created_at)
		VALUES ($1, $2, $3, $4)
	`

	s.db.Exec(query, config.ID, message, "sent", time.Now())

	_ = log
}
