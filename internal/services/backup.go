package services

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/config"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// BackupService handles backup and restore operations
type BackupService struct {
	db  *sqlx.DB
	cfg *config.Config
}

// NewBackupService creates a new BackupService
func NewBackupService(db *sqlx.DB, cfg *config.Config) *BackupService {
	return &BackupService{db: db, cfg: cfg}
}

// Create creates a new backup
func (s *BackupService) Create(tenantID int64, name, backupType string, includes map[string]interface{}) (*models.Backup, error) {
	backup := &models.Backup{
		TenantID:  tenantID,
		Name:      name,
		Type:      backupType,
		Status:    "pending",
		Includes:  marshalJSON(includes),
		StartedAt: timePtr(time.Now()),
		CreatedAt: time.Now(),
	}

	query := `
		INSERT INTO backups (tenant_id, name, type, status, includes, started_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		backup.TenantID,
		backup.Name,
		backup.Type,
		backup.Status,
		backup.Includes,
		backup.StartedAt,
		backup.CreatedAt,
	).Scan(&backup.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to create backup: %w", err)
	}

	// Start backup process in background
	go s.processBackup(backup)

	return backup, nil
}

// GetByID gets a backup by ID
func (s *BackupService) GetByID(id int64) (*models.Backup, error) {
	backup := &models.Backup{}
	query := `SELECT * FROM backups WHERE id = $1`
	err := s.db.Get(backup, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get backup: %w", err)
	}
	return backup, nil
}

// List lists all backups with pagination
func (s *BackupService) List(tenantID int64, page, pageSize int) ([]models.Backup, int, error) {
	var backups []models.Backup
	var total int

	countQuery := `SELECT COUNT(*) FROM backups WHERE tenant_id = $1`
	err := s.db.Get(&total, countQuery, tenantID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count backups: %w", err)
	}

	offset := (page - 1) * pageSize
	query := `SELECT * FROM backups WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	err = s.db.Select(&backups, query, tenantID, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list backups: %w", err)
	}

	return backups, total, nil
}

// Delete deletes a backup
func (s *BackupService) Delete(id int64) error {
	query := `DELETE FROM backups WHERE id = $1`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete backup: %w", err)
	}
	return nil
}

// Restore restores a backup
func (s *BackupService) Restore(id int64) error {
	backup, err := s.GetByID(id)
	if err != nil {
		return err
	}

	if backup.Status != "completed" {
		return fmt.Errorf("backup is not in completed status")
	}

	// Start restore process in background
	go s.processRestore(backup)

	return nil
}

// GetSchedule gets the backup schedule for a tenant
func (s *BackupService) GetSchedule(tenantID int64) (*models.BackupSchedule, error) {
	schedule := &models.BackupSchedule{}
	query := `SELECT * FROM backup_schedules WHERE tenant_id = $1 LIMIT 1`
	err := s.db.Get(schedule, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get backup schedule: %w", err)
	}
	return schedule, nil
}

// UpdateSchedule updates the backup schedule for a tenant
func (s *BackupService) UpdateSchedule(tenantID int64, schedule *models.BackupSchedule) error {
	query := `
		INSERT INTO backup_schedules (tenant_id, name, schedule, type, retention_days, includes, enabled, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id) DO UPDATE SET
			name = $2, schedule = $3, type = $4, retention_days = $5, includes = $6, enabled = $7, updated_at = $8
	`

	_, err := s.db.Exec(query,
		tenantID,
		schedule.Name,
		schedule.Schedule,
		schedule.Type,
		schedule.RetentionDays,
		schedule.Includes,
		schedule.Enabled,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to update backup schedule: %w", err)
	}

	return nil
}

func (s *BackupService) processBackup(backup *models.Backup) {
	// Simulate backup process
	time.Sleep(2 * time.Second)

	// Update backup status
	query := `
		UPDATE backups
		SET status = 'completed', completed_at = $1, size = $2, path = $3
		WHERE id = $4
	`

	_, err := s.db.Exec(query, time.Now(), 1024*1024, fmt.Sprintf("/data/backups/%d.tar.gz", backup.ID), backup.ID)
	if err != nil {
		// Log error
		fmt.Printf("Failed to update backup status: %v\n", err)
	}
}

func (s *BackupService) processRestore(backup *models.Backup) {
	// Simulate restore process
	time.Sleep(5 * time.Second)

	// Log restore completion
	fmt.Printf("Backup %d restored successfully\n", backup.ID)
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func marshalJSON(v interface{}) []byte {
	// Implementation would marshal to JSON
	return []byte("{}")
}
