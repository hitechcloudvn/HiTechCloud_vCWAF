package services

import (
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// GeoIPService handles GeoIP operations
type GeoIPService struct {
	db *sqlx.DB
}

// NewGeoIPService creates a new GeoIPService
func NewGeoIPService(db *sqlx.DB) *GeoIPService {
	return &GeoIPService{db: db}
}

// GetBlocklist gets the geo blocklist
func (s *GeoIPService) GetBlocklist(tenantID int64) ([]models.GeoBlocklist, error) {
	var blocklist []models.GeoBlocklist
	query := `SELECT * FROM geo_blocklist WHERE tenant_id = $1 AND enabled = true ORDER BY created_at DESC`
	err := s.db.Select(&blocklist, query, tenantID)
	return blocklist, err
}

// AddBlocklistEntry adds a geo blocklist entry
func (s *GeoIPService) AddBlocklistEntry(entry *models.GeoBlocklist) error {
	query := `
		INSERT INTO geo_blocklist (tenant_id, type, value, action, description, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		entry.TenantID,
		entry.Type,
		entry.Value,
		entry.Action,
		entry.Description,
		entry.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&entry.ID)

	return err
}

// UpdateBlocklistEntry updates a geo blocklist entry
func (s *GeoIPService) UpdateBlocklistEntry(entry *models.GeoBlocklist) error {
	query := `
		UPDATE geo_blocklist
		SET type = $1, value = $2, action = $3, description = $4, enabled = $5, updated_at = $6
		WHERE id = $7
	`

	_, err := s.db.Exec(query,
		entry.Type,
		entry.Value,
		entry.Action,
		entry.Description,
		entry.Enabled,
		time.Now(),
		entry.ID,
	)

	return err
}

// DeleteBlocklistEntry deletes a geo blocklist entry
func (s *GeoIPService) DeleteBlocklistEntry(id int64) error {
	query := `DELETE FROM geo_blocklist WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// GetASNInfo gets ASN information
func (s *GeoIPService) GetASNInfo(asn int) (map[string]interface{}, error) {
	info := make(map[string]interface{})
	
	// Check if ASN is blocked
	var blocked bool
	query := `SELECT EXISTS(SELECT 1 FROM asn_blocklist WHERE asn = $1 AND enabled = true)`
	s.db.Get(&blocked, query, asn)
	info["blocked"] = blocked

	// Get ASN details from blocklist if exists
	var entry models.ASNBlocklist
	query = `SELECT * FROM asn_blocklist WHERE asn = $1 LIMIT 1`
	err := s.db.Get(&entry, query, asn)
	if err == nil {
		info["org"] = entry.Org
		info["action"] = entry.Action
		info["description"] = entry.Description
	}

	return info, nil
}

// BlockASN blocks an ASN
func (s *GeoIPService) BlockASN(tenantID, asn int, org, action, description string) error {
	query := `
		INSERT INTO asn_blocklist (tenant_id, asn, org, action, description, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, asn) DO UPDATE SET
			org = $3, action = $4, description = $5, enabled = $6, updated_at = $8
	`

	_, err := s.db.Exec(query, tenantID, asn, org, action, description, true, time.Now(), time.Now())
	return err
}

// UnblockASN unblocks an ASN
func (s *GeoIPService) UnblockASN(tenantID, asn int) error {
	query := `UPDATE asn_blocklist SET enabled = false, updated_at = $1 WHERE tenant_id = $2 AND asn = $3`
	_, err := s.db.Exec(query, time.Now(), tenantID, asn)
	return err
}

// GetASNBlocklist gets the ASN blocklist
func (s *GeoIPService) GetASNBlocklist(tenantID int64) ([]models.ASNBlocklist, error) {
	var blocklist []models.ASNBlocklist
	query := `SELECT * FROM asn_blocklist WHERE tenant_id = $1 AND enabled = true ORDER BY created_at DESC`
	err := s.db.Select(&blocklist, query, tenantID)
	return blocklist, err
}

// GetAnalytics gets geo analytics
func (s *GeoIPService) GetAnalytics(siteID int64, days int) (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Requests by country
	var byCountry []struct {
		Country  string `db:"country"`
		Requests int    `db:"requests"`
		Blocked  int    `db:"blocked"`
	}
	query := `
		SELECT country, SUM(requests) as requests, SUM(blocked) as blocked
		FROM geo_analytics
		WHERE site_id = $1 AND date >= $2
		GROUP BY country
		ORDER BY requests DESC
		LIMIT 20
	`
	s.db.Select(&byCountry, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["by_country"] = byCountry

	// Requests by region
	var byRegion []struct {
		Region   string `db:"region"`
		Requests int    `db:"requests"`
	}
	query = `
		SELECT region, SUM(requests) as requests
		FROM geo_analytics
		WHERE site_id = $1 AND date >= $2
		GROUP BY region
		ORDER BY requests DESC
		LIMIT 10
	`
	s.db.Select(&byRegion, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["by_region"] = byRegion

	// Total blocked
	var totalBlocked int
	query = `SELECT COALESCE(SUM(blocked), 0) FROM geo_analytics WHERE site_id = $1 AND date >= $2`
	s.db.Get(&totalBlocked, query, siteID, time.Now().AddDate(0, 0, -days))
	analytics["total_blocked"] = totalBlocked

	return analytics, nil
}

// DetectVPN detects if an IP is a VPN
func (s *GeoIPService) DetectVPN(ip string) (bool, error) {
	var isVPN bool
	query := `SELECT COALESCE(is_vpn, false) FROM ip_reputation WHERE ip = $1`
	err := s.db.Get(&isVPN, query, ip)
	if err != nil {
		return false, nil
	}
	return isVPN, nil
}
