package services

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// ThreatIntelService handles threat intelligence operations
type ThreatIntelService struct {
	db *sqlx.DB
}

// NewThreatIntelService creates a new ThreatIntelService
func NewThreatIntelService(db *sqlx.DB) *ThreatIntelService {
	return &ThreatIntelService{db: db}
}

// CreateFeed creates a new threat feed
func (s *ThreatIntelService) CreateFeed(feed *models.ThreatFeed) error {
	query := `
		INSERT INTO threat_feeds (name, type, url, api_key, format, schedule, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		feed.Name,
		feed.Type,
		feed.URL,
		feed.APIKey,
		feed.Format,
		feed.Schedule,
		feed.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&feed.ID)

	return err
}

// GetFeedByID gets a threat feed by ID
func (s *ThreatIntelService) GetFeedByID(id int64) (*models.ThreatFeed, error) {
	feed := &models.ThreatFeed{}
	query := `SELECT * FROM threat_feeds WHERE id = $1`
	err := s.db.Get(feed, query, id)
	return feed, err
}

// ListFeeds lists all threat feeds
func (s *ThreatIntelService) ListFeeds() ([]models.ThreatFeed, error) {
	var feeds []models.ThreatFeed
	query := `SELECT * FROM threat_feeds ORDER BY created_at DESC`
	err := s.db.Select(&feeds, query)
	return feeds, err
}

// UpdateFeed updates a threat feed
func (s *ThreatIntelService) UpdateFeed(feed *models.ThreatFeed) error {
	query := `
		UPDATE threat_feeds
		SET name = $1, type = $2, url = $3, api_key = $4, format = $5, schedule = $6, enabled = $7, updated_at = $8
		WHERE id = $9
	`

	_, err := s.db.Exec(query,
		feed.Name,
		feed.Type,
		feed.URL,
		feed.APIKey,
		feed.Format,
		feed.Schedule,
		feed.Enabled,
		time.Now(),
		feed.ID,
	)

	return err
}

// DeleteFeed deletes a threat feed
func (s *ThreatIntelService) DeleteFeed(id int64) error {
	query := `DELETE FROM threat_feeds WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// SyncFeed syncs a threat feed
func (s *ThreatIntelService) SyncFeed(id int64) error {
	feed, err := s.GetFeedByID(id)
	if err != nil {
		return err
	}

	// Update sync status
	query := `UPDATE threat_feeds SET last_sync = $1, last_sync_status = 'syncing' WHERE id = $2`
	s.db.Exec(query, time.Now(), feed.ID)

	// Simulate sync process
	go func() {
		time.Sleep(5 * time.Second)

		// Update sync status to completed
		query := `UPDATE threat_feeds SET last_sync_status = 'completed', ioc_count = ioc_count + 100 WHERE id = $1`
		s.db.Exec(query, feed.ID)
	}()

	return nil
}

// ListIOCs lists all IOCs for a feed
func (s *ThreatIntelService) ListIOCs(feedID int64, page, pageSize int) ([]models.ThreatIOC, int, error) {
	var iocs []models.ThreatIOC
	var total int

	countQuery := `SELECT COUNT(*) FROM threat_iocs WHERE feed_id = $1`
	s.db.Get(&total, countQuery, feedID)

	offset := (page - 1) * pageSize
	query := `SELECT * FROM threat_iocs WHERE feed_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	err := s.db.Select(&iocs, query, feedID, pageSize, offset)

	return iocs, total, err
}

// CheckIndicator checks if an indicator is in threat intelligence
func (s *ThreatIntelService) CheckIndicator(indicatorType, value string) ([]models.ThreatIOC, error) {
	var iocs []models.ThreatIOC
	query := `SELECT * FROM threat_iocs WHERE type = $1 AND value = $2 AND (expires_at IS NULL OR expires_at > $3)`
	err := s.db.Select(&iocs, query, indicatorType, value, time.Now())
	return iocs, err
}

// GetAnalytics gets threat intelligence analytics
func (s *ThreatIntelService) GetAnalytics() (map[string]interface{}, error) {
	analytics := make(map[string]interface{})

	// Total feeds
	var totalFeeds int
	s.db.Get(&totalFeeds, `SELECT COUNT(*) FROM threat_feeds`)
	analytics["total_feeds"] = totalFeeds

	// Total IOCs
	var totalIOCs int
	s.db.Get(&totalIOCs, `SELECT COUNT(*) FROM threat_iocs`)
	analytics["total_iocs"] = totalIOCs

	// IOCs by type
	var iocsByType []struct {
		Type  string `db:"type"`
		Count int    `db:"count"`
	}
	s.db.Select(&iocsByType, `SELECT type, COUNT(*) as count FROM threat_iocs GROUP BY type`)
	analytics["iocs_by_type"] = iocsByType

	// IOCs by severity
	var iocsBySeverity []struct {
		Severity string `db:"severity"`
		Count    int    `db:"count"`
	}
	s.db.Select(&iocsBySeverity, `SELECT severity, COUNT(*) as count FROM threat_iocs GROUP BY severity`)
	analytics["iocs_by_severity"] = iocsBySeverity

	return analytics, nil
}

// AddIOC adds an IOC to a feed
func (s *ThreatIntelService) AddIOC(feedID int64, ioc *models.ThreatIOC) error {
	query := `
		INSERT INTO threat_iocs (feed_id, type, value, severity, confidence, tags, first_seen, last_seen, expires_at, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		feedID,
		ioc.Type,
		ioc.Value,
		ioc.Severity,
		ioc.Confidence,
		ioc.Tags,
		ioc.FirstSeen,
		ioc.LastSeen,
		ioc.ExpiresAt,
		ioc.Metadata,
		time.Now(),
	).Scan(&ioc.ID)

	return err
}

// ImportIOCs imports IOCs from JSON
func (s *ThreatIntelService) ImportIOCs(feedID int64, data []byte) error {
	var iocs []models.ThreatIOC
	if err := json.Unmarshal(data, &iocs); err != nil {
		return fmt.Errorf("failed to parse IOCs: %w", err)
	}

	for _, ioc := range iocs {
		if err := s.AddIOC(feedID, &ioc); err != nil {
			return err
		}
	}

	return nil
}
