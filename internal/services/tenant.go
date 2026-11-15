package services

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// TenantService handles multi-tenant operations
type TenantService struct {
	db *sqlx.DB
}

// NewTenantService creates a new TenantService
func NewTenantService(db *sqlx.DB) *TenantService {
	return &TenantService{db: db}
}

// Create creates a new tenant
func (s *TenantService) Create(req *models.CreateTenantRequest) (*models.Tenant, error) {
	tenant := &models.Tenant{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Config:      req.Config,
		Status:      "active",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	query := `
		INSERT INTO tenants (name, slug, description, config, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		tenant.Name,
		tenant.Slug,
		tenant.Description,
		tenant.Config,
		tenant.Status,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	).Scan(&tenant.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	return tenant, nil
}

// GetByID gets a tenant by ID
func (s *TenantService) GetByID(id int64) (*models.Tenant, error) {
	tenant := &models.Tenant{}
	query := `SELECT * FROM tenants WHERE id = $1`
	err := s.db.Get(tenant, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	return tenant, nil
}

// GetBySlug gets a tenant by slug
func (s *TenantService) GetBySlug(slug string) (*models.Tenant, error) {
	tenant := &models.Tenant{}
	query := `SELECT * FROM tenants WHERE slug = $1`
	err := s.db.Get(tenant, query, slug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	return tenant, nil
}

// List lists all tenants with pagination
func (s *TenantService) List(page, pageSize int) ([]models.Tenant, int, error) {
	var tenants []models.Tenant
	var total int

	// Get total count
	countQuery := `SELECT COUNT(*) FROM tenants`
	err := s.db.Get(&total, countQuery)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count tenants: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * pageSize
	query := `SELECT * FROM tenants ORDER BY id DESC LIMIT $1 OFFSET $2`
	err = s.db.Select(&tenants, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list tenants: %w", err)
	}

	return tenants, total, nil
}

// Update updates a tenant
func (s *TenantService) Update(id int64, req *models.UpdateTenantRequest) (*models.Tenant, error) {
	tenant, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		tenant.Name = req.Name
	}
	if req.Description != "" {
		tenant.Description = req.Description
	}
	if req.Config != nil {
		tenant.Config = req.Config
	}
	if req.Status != "" {
		tenant.Status = req.Status
	}
	tenant.UpdatedAt = time.Now()

	query := `
		UPDATE tenants
		SET name = $1, description = $2, config = $3, status = $4, updated_at = $5
		WHERE id = $6
	`

	_, err = s.db.Exec(query,
		tenant.Name,
		tenant.Description,
		tenant.Config,
		tenant.Status,
		tenant.UpdatedAt,
		tenant.ID,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update tenant: %w", err)
	}

	return tenant, nil
}

// Delete deletes a tenant
func (s *TenantService) Delete(id int64) error {
	query := `DELETE FROM tenants WHERE id = $1`
	_, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete tenant: %w", err)
	}
	return nil
}

// AddUser adds a user to a tenant
func (s *TenantService) AddUser(tenantID, userID int64, role string) error {
	query := `
		INSERT INTO tenant_users (tenant_id, user_id, role, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (tenant_id, user_id) DO UPDATE SET role = $3
	`
	_, err := s.db.Exec(query, tenantID, userID, role, time.Now())
	if err != nil {
		return fmt.Errorf("failed to add user to tenant: %w", err)
	}
	return nil
}

// RemoveUser removes a user from a tenant
func (s *TenantService) RemoveUser(tenantID, userID int64) error {
	query := `DELETE FROM tenant_users WHERE tenant_id = $1 AND user_id = $2`
	_, err := s.db.Exec(query, tenantID, userID)
	if err != nil {
		return fmt.Errorf("failed to remove user from tenant: %w", err)
	}
	return nil
}

// ListUsers lists all users in a tenant
func (s *TenantService) ListUsers(tenantID int64) ([]models.TenantUser, error) {
	var users []models.TenantUser
	query := `SELECT * FROM tenant_users WHERE tenant_id = $1 ORDER BY id`
	err := s.db.Select(&users, query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tenant users: %w", err)
	}
	return users, nil
}

// GetUserRole gets the role of a user in a tenant
func (s *TenantService) GetUserRole(tenantID, userID int64) (string, error) {
	var role string
	query := `SELECT role FROM tenant_users WHERE tenant_id = $1 AND user_id = $2`
	err := s.db.Get(&role, query, tenantID, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get user role: %w", err)
	}
	return role, nil
}

// ListSites lists all sites in a tenant
func (s *TenantService) ListSites(tenantID int64) ([]map[string]interface{}, error) {
	var sites []map[string]interface{}
	query := `SELECT * FROM sites WHERE tenant_id = $1 ORDER BY id`
	rows, err := s.db.Query(query, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tenant sites: %w", err)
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

		site := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			site[col] = val
		}
		sites = append(sites, site)
	}

	return sites, nil
}
