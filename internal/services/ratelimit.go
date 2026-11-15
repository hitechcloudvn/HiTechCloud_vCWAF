package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// RateLimitService handles rate limiting operations
type RateLimitService struct {
	db *sqlx.DB
}

// NewRateLimitService creates a new RateLimitService
func NewRateLimitService(db *sqlx.DB) *RateLimitService {
	return &RateLimitService{db: db}
}

// CreateRule creates a new rate limit rule
func (s *RateLimitService) CreateRule(rule *models.RateLimitRule) error {
	query := `
		INSERT INTO rate_limit_rules (site_id, tenant_id, name, description, type, algorithm, limit_value, window_seconds, burst_limit, burst_window, path_pattern, method, match_type, response_code, response_body, headers, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		rule.SiteID,
		rule.TenantID,
		rule.Name,
		rule.Description,
		rule.Type,
		rule.Algorithm,
		rule.LimitValue,
		rule.WindowSeconds,
		rule.BurstLimit,
		rule.BurstWindow,
		rule.PathPattern,
		rule.Method,
		rule.MatchType,
		rule.ResponseCode,
		rule.ResponseBody,
		rule.Headers,
		rule.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&rule.ID)

	return err
}

// GetRuleByID gets a rate limit rule by ID
func (s *RateLimitService) GetRuleByID(id int64) (*models.RateLimitRule, error) {
	rule := &models.RateLimitRule{}
	query := `SELECT * FROM rate_limit_rules WHERE id = $1`
	err := s.db.Get(rule, query, id)
	return rule, err
}

// ListRules lists all rate limit rules
func (s *RateLimitService) ListRules(tenantID int64) ([]models.RateLimitRule, error) {
	var rules []models.RateLimitRule
	query := `SELECT * FROM rate_limit_rules WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&rules, query, tenantID)
	return rules, err
}

// UpdateRule updates a rate limit rule
func (s *RateLimitService) UpdateRule(rule *models.RateLimitRule) error {
	query := `
		UPDATE rate_limit_rules
		SET name = $1, description = $2, type = $3, algorithm = $4, limit_value = $5, window_seconds = $6, burst_limit = $7, burst_window = $8, path_pattern = $9, method = $10, match_type = $11, response_code = $12, response_body = $13, headers = $14, enabled = $15, updated_at = $16
		WHERE id = $17
	`

	_, err := s.db.Exec(query,
		rule.Name,
		rule.Description,
		rule.Type,
		rule.Algorithm,
		rule.LimitValue,
		rule.WindowSeconds,
		rule.BurstLimit,
		rule.BurstWindow,
		rule.PathPattern,
		rule.Method,
		rule.MatchType,
		rule.ResponseCode,
		rule.ResponseBody,
		rule.Headers,
		rule.Enabled,
		time.Now(),
		rule.ID,
	)

	return err
}

// DeleteRule deletes a rate limit rule
func (s *RateLimitService) DeleteRule(id int64) error {
	query := `DELETE FROM rate_limit_rules WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// CheckRateLimit checks if a request should be rate limited
func (s *RateLimitService) CheckRateLimit(ruleID int64, key string) (bool, error) {
	rule, err := s.GetRuleByID(ruleID)
	if err != nil {
		return false, err
	}

	// Get current counter
	var counter int
	query := `SELECT COALESCE(SUM(counter), 0) FROM rate_limit_counters WHERE rule_id = $1 AND key = $2 AND window_end > $3`
	err = s.db.Get(&counter, query, ruleID, key, time.Now())
	if err != nil {
		counter = 0
	}

	// Check if limit exceeded
	if counter >= rule.LimitValue {
		return true, nil
	}

	// Increment counter
	windowStart := time.Now()
	windowEnd := windowStart.Add(time.Duration(rule.WindowSeconds) * time.Second)

	query = `
		INSERT INTO rate_limit_counters (rule_id, key, counter, window_start, window_end, created_at)
		VALUES ($1, $2, 1, $3, $4, $5)
		ON CONFLICT (rule_id, key) DO UPDATE SET counter = counter + 1
	`
	s.db.Exec(query, ruleID, key, windowStart, windowEnd, time.Now())

	return false, nil
}

// TestRateLimit tests a rate limit rule
func (s *RateLimitService) TestRateLimit(ruleID int64, key string) (map[string]interface{}, error) {
	rule, err := s.GetRuleByID(ruleID)
	if err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	result["rule_id"] = ruleID
	result["key"] = key
	result["limit"] = rule.LimitValue
	result["window"] = rule.WindowSeconds

	// Get current counter
	var counter int
	query := `SELECT COALESCE(SUM(counter), 0) FROM rate_limit_counters WHERE rule_id = $1 AND key = $2 AND window_end > $3`
	s.db.Get(&counter, query, ruleID, key, time.Now())

	result["current"] = counter
	result["remaining"] = rule.LimitValue - counter
	result["exceeded"] = counter >= rule.LimitValue

	return result, nil
}

// GetAnalytics gets rate limit analytics
func (s *RateLimitService) GetAnalytics(tenantID int64) (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total rules
	var totalRules int
	s.db.Get(&totalRules, `SELECT COUNT(*) FROM rate_limit_rules WHERE tenant_id = $1`, tenantID)
	analytics["total_rules"] = totalRules

	// Total rate limited requests
	var totalLimited int
	s.db.Get(&totalLimited, `SELECT COUNT(*) FROM rate_limit_logs WHERE created_at >= $1`, time.Now().AddDate(0, 0, -7))
	analytics["total_limited_7d"] = totalLimited

	// Rate limited by rule
	var byRule []struct {
		RuleID int `db:"rule_id"`
		Count  int `db:"count"`
	}
	s.db.Select(&byRule, `SELECT rule_id, COUNT(*) as count FROM rate_limit_logs GROUP BY rule_id ORDER BY count DESC LIMIT 10`)
	analytics["top_rules"] = byRule

	return analytics, nil
}

// LogRateLimit logs a rate limit event
func (s *RateLimitService) LogRateLimit(ruleID, siteID int64, key, ip, path, action string) error {
	query := `
		INSERT INTO rate_limit_logs (rule_id, site_id, key, ip, path, action, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := s.db.Exec(query, ruleID, siteID, key, ip, path, action, time.Now())
	return err
}
