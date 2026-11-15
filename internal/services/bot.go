package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// BotService handles bot management operations
type BotService struct {
	db *sqlx.DB
}

// NewBotService creates a new BotService
func NewBotService(db *sqlx.DB) *BotService {
	return &BotService{db: db}
}

// CreateRule creates a new bot rule
func (s *BotService) CreateRule(rule *models.BotRule) error {
	query := `
		INSERT INTO bot_rules (site_id, tenant_id, name, description, conditions, action, score, priority, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		rule.SiteID,
		rule.TenantID,
		rule.Name,
		rule.Description,
		rule.Conditions,
		rule.Action,
		rule.Score,
		rule.Priority,
		rule.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&rule.ID)

	return err
}

// GetRuleByID gets a bot rule by ID
func (s *BotService) GetRuleByID(id int64) (*models.BotRule, error) {
	rule := &models.BotRule{}
	query := `SELECT * FROM bot_rules WHERE id = $1`
	err := s.db.Get(rule, query, id)
	return rule, err
}

// ListRules lists all bot rules
func (s *BotService) ListRules(tenantID int64) ([]models.BotRule, error) {
	var rules []models.BotRule
	query := `SELECT * FROM bot_rules WHERE tenant_id = $1 ORDER BY priority DESC, created_at DESC`
	err := s.db.Select(&rules, query, tenantID)
	return rules, err
}

// UpdateRule updates a bot rule
func (s *BotService) UpdateRule(rule *models.BotRule) error {
	query := `
		UPDATE bot_rules
		SET name = $1, description = $2, conditions = $3, action = $4, score = $5, priority = $6, enabled = $7, updated_at = $8
		WHERE id = $9
	`

	_, err := s.db.Exec(query,
		rule.Name,
		rule.Description,
		rule.Conditions,
		rule.Action,
		rule.Score,
		rule.Priority,
		rule.Enabled,
		time.Now(),
		rule.ID,
	)

	return err
}

// DeleteRule deletes a bot rule
func (s *BotService) DeleteRule(id int64) error {
	query := `DELETE FROM bot_rules WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// GetAnalytics gets bot analytics
func (s *BotService) GetAnalytics(siteID int64, days int) (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total requests
	var totalRequests, botRequests, humanRequests int
	query := `
		SELECT COALESCE(SUM(total_requests), 0), COALESCE(SUM(bot_requests), 0), COALESCE(SUM(human_requests), 0)
		FROM bot_analytics
		WHERE site_id = $1 AND date >= $2
	`
	s.db.Get(&totalRequests, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["total_requests"] = totalRequests
	analytics["bot_requests"] = botRequests
	analytics["human_requests"] = humanRequests

	// Challenged, blocked, passed
	var challenged, blocked, passed int
	query = `
		SELECT COALESCE(SUM(challenged), 0), COALESCE(SUM(blocked), 0), COALESCE(SUM(passed), 0)
		FROM bot_analytics
		WHERE site_id = $1 AND date >= $2
	`
	s.db.Get(&challenged, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["challenged"] = challenged
	analytics["blocked"] = blocked
	analytics["passed"] = passed

	// Daily trend
	var dailyTrend []struct {
		Date     string `db:"date"`
		Requests int    `db:"requests"`
		Bots     int    `db:"bots"`
	}
	query = `
		SELECT date::text, SUM(total_requests) as requests, SUM(bot_requests) as bots
		FROM bot_analytics
		WHERE site_id = $1 AND date >= $2
		GROUP BY date
		ORDER BY date
	`
	s.db.Select(&dailyTrend, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["daily_trend"] = dailyTrend

	return analytics, nil
}

// AddAllowlist adds an entry to the bot allowlist
func (s *BotService) AddAllowlist(entry *models.BotRule) error {
	query := `
		INSERT INTO bot_allowlist (site_id, tenant_id, type, value, description, enabled, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		entry.SiteID,
		entry.TenantID,
		"user_agent",
		entry.Name,
		entry.Description,
		true,
		time.Now(),
	).Scan(&entry.ID)

	return err
}

// ListAllowlist lists bot allowlist entries
func (s *BotService) ListAllowlist(tenantID int64) ([]map[string]interface{}, error) {
	var entries []map[string]interface{}
	query := `SELECT * FROM bot_allowlist WHERE tenant_id = $1 AND enabled = true ORDER BY created_at DESC`
	rows, err := s.db.Query(query, tenantID)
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

		entry := make(map[string]interface{})
		for i, col := range columns {
			entry[col] = values[i]
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// ListFingerprints lists bot fingerprints
func (s *BotService) ListFingerprints(limit int) ([]models.BotFingerprint, error) {
	var fingerprints []models.BotFingerprint
	query := `SELECT * FROM bot_fingerprints ORDER BY last_seen DESC LIMIT $1`
	err := s.db.Select(&fingerprints, query, limit)
	return fingerprints, err
}

// RecordFingerprint records a bot fingerprint
func (s *BotService) RecordFingerprint(fp *models.BotFingerprint) error {
	query := `
		INSERT INTO bot_fingerprints (fingerprint, ip, user_agent, headers, score, classification, last_seen, request_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (fingerprint) DO UPDATE SET
			ip = $2, user_agent = $3, headers = $4, score = $5, classification = $6, last_seen = $7, request_count = bot_fingerprints.request_count + 1, updated_at = $10
		RETURNING id
	`

	err := s.db.QueryRow(query,
		fp.Fingerprint,
		fp.IP,
		fp.UserAgent,
		fp.Headers,
		fp.Score,
		fp.Classification,
		time.Now(),
		1,
		time.Now(),
		time.Now(),
	).Scan(&fp.ID)

	return err
}

// CheckBot checks if a request is from a bot
func (s *BotService) CheckBot(siteID int64, fingerprint, ip, userAgent string) (string, int, error) {
	// Check fingerprint
	var fp models.BotFingerprint
	query := `SELECT * FROM bot_fingerprints WHERE fingerprint = $1`
	err := s.db.Get(&fp, query, fingerprint)
	if err == nil {
		return fp.Classification, fp.Score, nil
	}

	// Check allowlist
	var allowed bool
	query = `SELECT EXISTS(SELECT 1 FROM bot_allowlist WHERE site_id = $1 AND value = $2 AND enabled = true)`
	s.db.Get(&allowed, query, siteID, userAgent)
	if allowed {
		return "good_bot", 100, nil
	}

	// Default
	return "unknown", 50, nil
}
