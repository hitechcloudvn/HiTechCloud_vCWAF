package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// IPReputationService handles IP reputation operations
type IPReputationService struct {
	db *sqlx.DB
}

// NewIPReputationService creates a new IPReputationService
func NewIPReputationService(db *sqlx.DB) *IPReputationService {
	return &IPReputationService{db: db}
}

// GetByIP gets reputation for an IP
func (s *IPReputationService) GetByIP(ip string) (*models.IPReputation, error) {
	rep := &models.IPReputation{}
	query := `SELECT * FROM ip_reputation WHERE ip = $1`
	err := s.db.Get(rep, query, ip)
	return rep, err
}

// CheckIP checks IP reputation and returns score
func (s *IPReputationService) CheckIP(ip string) (int, string, error) {
	rep, err := s.GetByIP(ip)
	if err != nil {
		// Return default score if not found
		return 50, "unknown", nil
	}
	return rep.Score, rep.Classification, nil
}

// Update updates IP reputation
func (s *IPReputationService) Update(rep *models.IPReputation) error {
	query := `
		INSERT INTO ip_reputation (ip, score, classification, sources, country, asn, org, is_proxy, is_vpn, is_tor, is_hosting, last_updated, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (ip) DO UPDATE SET
			score = $2, classification = $3, sources = $4, country = $5, asn = $6, org = $7,
			is_proxy = $8, is_vpn = $9, is_tor = $10, is_hosting = $11, last_updated = $12
	`

	_, err := s.db.Exec(query,
		rep.IP,
		rep.Score,
		rep.Classification,
		rep.Sources,
		rep.Country,
		rep.ASN,
		rep.Org,
		rep.IsProxy,
		rep.IsVPN,
		rep.IsTor,
		rep.IsHosting,
		time.Now(),
		time.Now(),
	)

	return err
}

// ListSources lists all reputation sources
func (s *IPReputationService) ListSources() ([]models.ReputationSource, error) {
	var sources []models.ReputationSource
	query := `SELECT * FROM reputation_sources ORDER BY created_at DESC`
	err := s.db.Select(&sources, query)
	return sources, err
}

// AddSource adds a reputation source
func (s *IPReputationService) AddSource(source *models.ReputationSource) error {
	query := `
		INSERT INTO reputation_sources (name, type, url, api_key, weight, schedule, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		source.Name,
		source.Type,
		source.URL,
		source.APIKey,
		source.Weight,
		source.Schedule,
		source.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&source.ID)

	return err
}

// UpdateSource updates a reputation source
func (s *IPReputationService) UpdateSource(source *models.ReputationSource) error {
	query := `
		UPDATE reputation_sources
		SET name = $1, type = $2, url = $3, api_key = $4, weight = $5, schedule = $6, enabled = $7, updated_at = $8
		WHERE id = $9
	`

	_, err := s.db.Exec(query,
		source.Name,
		source.Type,
		source.URL,
		source.APIKey,
		source.Weight,
		source.Schedule,
		source.Enabled,
		time.Now(),
		source.ID,
	)

	return err
}

// DeleteSource deletes a reputation source
func (s *IPReputationService) DeleteSource(id int64) error {
	query := `DELETE FROM reputation_sources WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// GetAnalytics gets IP reputation analytics
func (s *IPReputationService) GetAnalytics() (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total IPs tracked
	var totalIPs int
	s.db.Get(&totalIPs, `SELECT COUNT(*) FROM ip_reputation`)
	analytics["total_ips"] = totalIPs

	// IPs by classification
	var byClassification []struct {
		Classification string `db:"classification"`
		Count          int    `db:"count"`
	}
	s.db.Select(&byClassification, `SELECT classification, COUNT(*) as count FROM ip_reputation GROUP BY classification`)
	analytics["by_classification"] = byClassification

	// IPs by country
	var byCountry []struct {
		Country string `db:"country"`
		Count   int    `db:"count"`
	}
	s.db.Select(&byCountry, `SELECT country, COUNT(*) as count FROM ip_reputation GROUP BY country ORDER BY count DESC LIMIT 10`)
	analytics["top_countries"] = byCountry

	// VPN/Proxy/Tor stats
	var vpnCount, proxyCount, torCount, hostingCount int
	s.db.Get(&vpnCount, `SELECT COUNT(*) FROM ip_reputation WHERE is_vpn = true`)
	s.db.Get(&proxyCount, `SELECT COUNT(*) FROM ip_reputation WHERE is_proxy = true`)
	s.db.Get(&torCount, `SELECT COUNT(*) FROM ip_reputation WHERE is_tor = true`)
	s.db.Get(&hostingCount, `SELECT COUNT(*) FROM ip_reputation WHERE is_hosting = true`)

	analytics["vpn_count"] = vpnCount
	analytics["proxy_count"] = proxyCount
	analytics["tor_count"] = torCount
	analytics["hosting_count"] = hostingCount

	return analytics, nil
}

// AddHistory adds reputation history entry
func (s *IPReputationService) AddHistory(ip string, score int, source string, details map[string]interface{}) error {
	query := `
		INSERT INTO reputation_history (ip, score, source, details, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := s.db.Exec(query, ip, score, source, details, time.Now())
	return err
}

// GetHistory gets reputation history for an IP
func (s *IPReputationService) GetHistory(ip string, limit int) ([]map[string]interface{}, error) {
	var history []map[string]interface{}
	query := `SELECT * FROM reputation_history WHERE ip = $1 ORDER BY created_at DESC LIMIT $2`
	rows, err := s.db.Query(query, ip, limit)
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
		history = append(history, entry)
	}

	return history, nil
}
