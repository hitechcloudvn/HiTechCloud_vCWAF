package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// Tenant represents a multi-tenant organization
type Tenant struct {
	ID          int64           `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Slug        string          `json:"slug" db:"slug"`
	Description string          `json:"description" db:"description"`
	Config      json.RawMessage `json:"config" db:"config"`
	Status      string          `json:"status" db:"status"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// TenantUser represents a user in a tenant
type TenantUser struct {
	ID        int64     `json:"id" db:"id"`
	TenantID  int64     `json:"tenant_id" db:"tenant_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Role      string    `json:"role" db:"role"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CreateTenantRequest represents the request to create a tenant
type CreateTenantRequest struct {
	Name        string          `json:"name" binding:"required"`
	Slug        string          `json:"slug" binding:"required"`
	Description string          `json:"description"`
	Config      json.RawMessage `json:"config"`
}

// UpdateTenantRequest represents the request to update a tenant
type UpdateTenantRequest struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Config      json.RawMessage `json:"config"`
	Status      string          `json:"status"`
}

// APIDefinition represents an API definition (OpenAPI/Swagger)
type APIDefinition struct {
	ID          int64           `json:"id" db:"id"`
	SiteID      int64           `json:"site_id" db:"site_id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Schema      json.RawMessage `json:"schema" db:"schema"`
	Version     string          `json:"version" db:"version"`
	BasePath    string          `json:"base_path" db:"base_path"`
	Enabled     bool            `json:"enabled" db:"enabled"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// APIKey represents an API key
type APIKey struct {
	ID          int64           `json:"id" db:"id"`
	SiteID      int64           `json:"site_id" db:"site_id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Name        string          `json:"name" db:"name"`
	KeyHash     string          `json:"-" db:"key_hash"`
	KeyPrefix   string          `json:"key_prefix" db:"key_prefix"`
	Key         string          `json:"key,omitempty" db:"-"`
	Permissions json.RawMessage `json:"permissions" db:"permissions"`
	RateLimit   int             `json:"rate_limit" db:"rate_limit"`
	ExpiresAt   *time.Time      `json:"expires_at" db:"expires_at"`
	LastUsedAt  *time.Time      `json:"last_used_at" db:"last_used_at"`
	Enabled     bool            `json:"enabled" db:"enabled"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// JWTConfig represents JWT configuration
type JWTConfig struct {
	ID               int64           `json:"id" db:"id"`
	SiteID           int64           `json:"site_id" db:"site_id"`
	TenantID         int64           `json:"tenant_id" db:"tenant_id"`
	Name             string          `json:"name" db:"name"`
	Issuer           string          `json:"issuer" db:"issuer"`
	Audience         string          `json:"audience" db:"audience"`
	Secret           string          `json:"secret,omitempty" db:"secret"`
	PublicKey        string          `json:"public_key,omitempty" db:"public_key"`
	Algorithm        string          `json:"algorithm" db:"algorithm"`
	Expiration       int             `json:"expiration" db:"expiration"`
	RefreshEnabled   bool            `json:"refresh_enabled" db:"refresh_enabled"`
	RefreshExpiration int            `json:"refresh_expiration" db:"refresh_expiration"`
	ClaimsMapping    json.RawMessage `json:"claims_mapping" db:"claims_mapping"`
	RequiredClaims   json.RawMessage `json:"required_claims" db:"required_claims"`
	Enabled          bool            `json:"enabled" db:"enabled"`
	CreatedAt        time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" db:"updated_at"`
}

// RevokedJWT represents a revoked JWT
type RevokedJWT struct {
	ID        int64     `json:"id" db:"id"`
	JTI       string    `json:"jti" db:"jti"`
	RevokedAt time.Time `json:"revoked_at" db:"revoked_at"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Reason    string    `json:"reason" db:"reason"`
}

// GraphQLConfig represents GraphQL security configuration
type GraphQLConfig struct {
	ID                  int64           `json:"id" db:"id"`
	SiteID              int64           `json:"site_id" db:"site_id"`
	TenantID            int64           `json:"tenant_id" db:"tenant_id"`
	Name                string          `json:"name" db:"name"`
	Endpoint            string          `json:"endpoint" db:"endpoint"`
	MaxDepth            int             `json:"max_depth" db:"max_depth"`
	MaxComplexity       int             `json:"max_complexity" db:"max_complexity"`
	MaxAliases          int             `json:"max_aliases" db:"max_aliases"`
	MaxBatchQueries     int             `json:"max_batch_queries" db:"max_batch_queries"`
	IntrospectionEnabled bool           `json:"introspection_enabled" db:"introspection_enabled"`
	FieldAccessRules    json.RawMessage `json:"field_access_rules" db:"field_access_rules"`
	RateLimitPerQuery   int             `json:"rate_limit_per_query" db:"rate_limit_per_query"`
	Enabled             bool            `json:"enabled" db:"enabled"`
	CreatedAt           time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at" db:"updated_at"`
}

// BotRule represents a bot management rule
type BotRule struct {
	ID          int64           `json:"id" db:"id"`
	SiteID      int64           `json:"site_id" db:"site_id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Conditions  json.RawMessage `json:"conditions" db:"conditions"`
	Action      string          `json:"action" db:"action"`
	Score       int             `json:"score" db:"score"`
	Priority    int             `json:"priority" db:"priority"`
	Enabled     bool            `json:"enabled" db:"enabled"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// BotFingerprint represents a bot fingerprint
type BotFingerprint struct {
	ID             int64           `json:"id" db:"id"`
	Fingerprint    string          `json:"fingerprint" db:"fingerprint"`
	IP             string          `json:"ip" db:"ip"`
	UserAgent      string          `json:"user_agent" db:"user_agent"`
	Headers        json.RawMessage `json:"headers" db:"headers"`
	Score          int             `json:"score" db:"score"`
	Classification string          `json:"classification" db:"classification"`
	LastSeen       *time.Time      `json:"last_seen" db:"last_seen"`
	RequestCount   int             `json:"request_count" db:"request_count"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at" db:"updated_at"`
}

// RateLimitRule represents a rate limiting rule
type RateLimitRule struct {
	ID            int64           `json:"id" db:"id"`
	SiteID        int64           `json:"site_id" db:"site_id"`
	TenantID      int64           `json:"tenant_id" db:"tenant_id"`
	Name          string          `json:"name" db:"name"`
	Description   string          `json:"description" db:"description"`
	Type          string          `json:"type" db:"type"`
	Algorithm     string          `json:"algorithm" db:"algorithm"`
	LimitValue    int             `json:"limit_value" db:"limit_value"`
	WindowSeconds int             `json:"window_seconds" db:"window_seconds"`
	BurstLimit    *int            `json:"burst_limit" db:"burst_limit"`
	BurstWindow   *int            `json:"burst_window" db:"burst_window"`
	PathPattern   string          `json:"path_pattern" db:"path_pattern"`
	Method        string          `json:"method" db:"method"`
	MatchType     string          `json:"match_type" db:"match_type"`
	ResponseCode  int             `json:"response_code" db:"response_code"`
	ResponseBody  string          `json:"response_body" db:"response_body"`
	Headers       json.RawMessage `json:"headers" db:"headers"`
	Enabled       bool            `json:"enabled" db:"enabled"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

// IPReputation represents IP reputation data
type IPReputation struct {
	ID             int64           `json:"id" db:"id"`
	IP             string          `json:"ip" db:"ip"`
	Score          int             `json:"score" db:"score"`
	Classification string          `json:"classification" db:"classification"`
	Sources        json.RawMessage `json:"sources" db:"sources"`
	Country        string          `json:"country" db:"country"`
	ASN            int             `json:"asn" db:"asn"`
	Org            string          `json:"org" db:"org"`
	IsProxy        bool            `json:"is_proxy" db:"is_proxy"`
	IsVPN          bool            `json:"is_vpn" db:"is_vpn"`
	IsTor          bool            `json:"is_tor" db:"is_tor"`
	IsHosting      bool            `json:"is_hosting" db:"is_hosting"`
	LastUpdated    time.Time       `json:"last_updated" db:"last_updated"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

// ReputationSource represents a reputation data source
type ReputationSource struct {
	ID        int64      `json:"id" db:"id"`
	Name      string     `json:"name" db:"name"`
	Type      string     `json:"type" db:"type"`
	URL       string     `json:"url" db:"url"`
	APIKey    string     `json:"api_key,omitempty" db:"api_key"`
	Weight    int        `json:"weight" db:"weight"`
	Schedule  string     `json:"schedule" db:"schedule"`
	LastSync  *time.Time `json:"last_sync" db:"last_sync"`
	Enabled   bool       `json:"enabled" db:"enabled"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
}

// ThreatFeed represents a threat intelligence feed
type ThreatFeed struct {
	ID             int64      `json:"id" db:"id"`
	Name           string     `json:"name" db:"name"`
	Type           string     `json:"type" db:"type"`
	URL            string     `json:"url" db:"url"`
	APIKey         string     `json:"api_key,omitempty" db:"api_key"`
	Format         string     `json:"format" db:"format"`
	Schedule       string     `json:"schedule" db:"schedule"`
	LastSync       *time.Time `json:"last_sync" db:"last_sync"`
	LastSyncStatus string     `json:"last_sync_status" db:"last_sync_status"`
	IOCCount       int        `json:"ioc_count" db:"ioc_count"`
	Enabled        bool       `json:"enabled" db:"enabled"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at" db:"updated_at"`
}

// ThreatIOC represents an Indicator of Compromise
type ThreatIOC struct {
	ID         int64           `json:"id" db:"id"`
	FeedID     int64           `json:"feed_id" db:"feed_id"`
	Type       string          `json:"type" db:"type"`
	Value      string          `json:"value" db:"value"`
	Severity   string          `json:"severity" db:"severity"`
	Confidence int             `json:"confidence" db:"confidence"`
	Tags       json.RawMessage `json:"tags" db:"tags"`
	FirstSeen  *time.Time      `json:"first_seen" db:"first_seen"`
	LastSeen   *time.Time      `json:"last_seen" db:"last_seen"`
	ExpiresAt  *time.Time      `json:"expires_at" db:"expires_at"`
	Metadata   json.RawMessage `json:"metadata" db:"metadata"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
}

// GeoBlocklist represents a geo blocking rule
type GeoBlocklist struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	Type        string    `json:"type" db:"type"`
	Value       string    `json:"value" db:"value"`
	Action      string    `json:"action" db:"action"`
	Description string    `json:"description" db:"description"`
	Enabled     bool      `json:"enabled" db:"enabled"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// ASNBlocklist represents an ASN blocking rule
type ASNBlocklist struct {
	ID          int64     `json:"id" db:"id"`
	TenantID    int64     `json:"tenant_id" db:"tenant_id"`
	ASN         int       `json:"asn" db:"asn"`
	Org         string    `json:"org" db:"org"`
	Action      string    `json:"action" db:"action"`
	Description string    `json:"description" db:"description"`
	Enabled     bool      `json:"enabled" db:"enabled"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Webhook represents a webhook configuration
type Webhook struct {
	ID          int64           `json:"id" db:"id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Name        string          `json:"name" db:"name"`
	URL         string          `json:"url" db:"url"`
	Secret      string          `json:"secret,omitempty" db:"secret"`
	Events      json.RawMessage `json:"events" db:"events"`
	Headers     json.RawMessage `json:"headers" db:"headers"`
	RetryCount  int             `json:"retry_count" db:"retry_count"`
	RetryDelay  int             `json:"retry_delay" db:"retry_delay"`
	Timeout     int             `json:"timeout" db:"timeout"`
	Enabled     bool            `json:"enabled" db:"enabled"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// WebhookLog represents a webhook delivery log
type WebhookLog struct {
	ID           int64           `json:"id" db:"id"`
	WebhookID    int64           `json:"webhook_id" db:"webhook_id"`
	EventType    string          `json:"event_type" db:"event_type"`
	Payload      json.RawMessage `json:"payload" db:"payload"`
	ResponseCode int             `json:"response_code" db:"response_code"`
	ResponseBody string          `json:"response_body" db:"response_body"`
	Error        string          `json:"error" db:"error"`
	Attempt      int             `json:"attempt" db:"attempt"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

// SIEMConfig represents a SIEM integration configuration
type SIEMConfig struct {
	ID           int64           `json:"id" db:"id"`
	TenantID     int64           `json:"tenant_id" db:"tenant_id"`
	Name         string          `json:"name" db:"name"`
	Type         string          `json:"type" db:"type"`
	URL          string          `json:"url" db:"url"`
	APIKey       string          `json:"api_key,omitempty" db:"api_key"`
	Token        string          `json:"token,omitempty" db:"token"`
	IndexName    string          `json:"index_name" db:"index_name"`
	SourceType   string          `json:"source_type" db:"source_type"`
	Format       string          `json:"format" db:"format"`
	BatchSize    int             `json:"batch_size" db:"batch_size"`
	FlushInterval int            `json:"flush_interval" db:"flush_interval"`
	Enabled      bool            `json:"enabled" db:"enabled"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

// SyslogConfig represents a syslog configuration
type SyslogConfig struct {
	ID         int64           `json:"id" db:"id"`
	TenantID   int64           `json:"tenant_id" db:"tenant_id"`
	Name       string          `json:"name" db:"name"`
	Server     string          `json:"server" db:"server"`
	Port       int             `json:"port" db:"port"`
	Protocol   string          `json:"protocol" db:"protocol"`
	Facility   int             `json:"facility" db:"facility"`
	Severity   string          `json:"severity" db:"severity"`
	Format     string          `json:"format" db:"format"`
	TLSEnabled bool            `json:"tls_enabled" db:"tls_enabled"`
	TLSCert    string          `json:"tls_cert,omitempty" db:"tls_cert"`
	TLSKey     string          `json:"tls_key,omitempty" db:"tls_key"`
	CACert     string          `json:"ca_cert,omitempty" db:"ca_cert"`
	TemplateID *int64          `json:"template_id" db:"template_id"`
	Filter     json.RawMessage `json:"filter" db:"filter"`
	Enabled    bool            `json:"enabled" db:"enabled"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

// SyslogTemplate represents a syslog message template
type SyslogTemplate struct {
	ID          int64           `json:"id" db:"id"`
	Name        string          `json:"name" db:"name"`
	Description string          `json:"description" db:"description"`
	Template    string          `json:"template" db:"template"`
	Fields      json.RawMessage `json:"fields" db:"fields"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// ClusterNode represents a cluster node
type ClusterNode struct {
	ID            int64           `json:"id" db:"id"`
	NodeID        string          `json:"node_id" db:"node_id"`
	Name          string          `json:"name" db:"name"`
	Host          string          `json:"host" db:"host"`
	Port          int             `json:"port" db:"port"`
	Role          string          `json:"role" db:"role"`
	Status        string          `json:"status" db:"status"`
	LastHeartbeat *time.Time      `json:"last_heartbeat" db:"last_heartbeat"`
	Metadata      json.RawMessage `json:"metadata" db:"metadata"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

// Backup represents a backup
type Backup struct {
	ID          int64           `json:"id" db:"id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Name        string          `json:"name" db:"name"`
	Type        string          `json:"type" db:"type"`
	Status      string          `json:"status" db:"status"`
	Size        int64           `json:"size" db:"size"`
	Path        string          `json:"path" db:"path"`
	Checksum    string          `json:"checksum" db:"checksum"`
	Includes    json.RawMessage `json:"includes" db:"includes"`
	Metadata    json.RawMessage `json:"metadata" db:"metadata"`
	StartedAt   *time.Time      `json:"started_at" db:"started_at"`
	CompletedAt *time.Time      `json:"completed_at" db:"completed_at"`
	ExpiresAt   *time.Time      `json:"expires_at" db:"expires_at"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
}

// BackupSchedule represents a backup schedule
type BackupSchedule struct {
	ID            int64           `json:"id" db:"id"`
	TenantID      int64           `json:"tenant_id" db:"tenant_id"`
	Name          string          `json:"name" db:"name"`
	Schedule      string          `json:"schedule" db:"schedule"`
	Type          string          `json:"type" db:"type"`
	RetentionDays int             `json:"retention_days" db:"retention_days"`
	Includes      json.RawMessage `json:"includes" db:"includes"`
	Enabled       bool            `json:"enabled" db:"enabled"`
	LastRun       *time.Time      `json:"last_run" db:"last_run"`
	NextRun       *time.Time      `json:"next_run" db:"next_run"`
	CreatedAt     time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at" db:"updated_at"`
}

// GatewayRoute represents an API gateway route
type GatewayRoute struct {
	ID           int64           `json:"id" db:"id"`
	TenantID     int64           `json:"tenant_id" db:"tenant_id"`
	Name         string          `json:"name" db:"name"`
	Path         string          `json:"path" db:"path"`
	Methods      json.RawMessage `json:"methods" db:"methods"`
	UpstreamID   *int64          `json:"upstream_id" db:"upstream_id"`
	StripPath    bool            `json:"strip_path" db:"strip_path"`
	PreserveHost bool            `json:"preserve_host" db:"preserve_host"`
	Protocols    json.RawMessage `json:"protocols" db:"protocols"`
	Plugins      json.RawMessage `json:"plugins" db:"plugins"`
	Priority     int             `json:"priority" db:"priority"`
	Enabled      bool            `json:"enabled" db:"enabled"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

// GatewayUpstream represents an API gateway upstream
type GatewayUpstream struct {
	ID          int64           `json:"id" db:"id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Name        string          `json:"name" db:"name"`
	Algorithm   string          `json:"algorithm" db:"algorithm"`
	HealthCheck json.RawMessage `json:"health_check" db:"health_check"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// GatewayTarget represents an API gateway target
type GatewayTarget struct {
	ID         int64     `json:"id" db:"id"`
	UpstreamID int64     `json:"upstream_id" db:"upstream_id"`
	Target     string    `json:"target" db:"target"`
	Weight     int       `json:"weight" db:"weight"`
	Health     string    `json:"health" db:"health"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// GatewayConsumer represents an API gateway consumer
type GatewayConsumer struct {
	ID          int64           `json:"id" db:"id"`
	TenantID    int64           `json:"tenant_id" db:"tenant_id"`
	Username    string          `json:"username" db:"username"`
	CustomID    string          `json:"custom_id" db:"custom_id"`
	Credentials json.RawMessage `json:"credentials" db:"credentials"`
	Metadata    json.RawMessage `json:"metadata" db:"metadata"`
	Enabled     bool            `json:"enabled" db:"enabled"`
	CreatedAt   time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at" db:"updated_at"`
}

// GatewayPlugin represents an API gateway plugin
type GatewayPlugin struct {
	ID         int64           `json:"id" db:"id"`
	TenantID   int64           `json:"tenant_id" db:"tenant_id"`
	Name       string          `json:"name" db:"name"`
	RouteID    *int64          `json:"route_id" db:"route_id"`
	ConsumerID *int64          `json:"consumer_id" db:"consumer_id"`
	Config     json.RawMessage `json:"config" db:"config"`
	Enabled    bool            `json:"enabled" db:"enabled"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

// Pagination represents pagination parameters
type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

// ListResponse represents a paginated list response
type ListResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NullString is a nullable string
type NullString struct {
	sql.NullString
}

// NullInt64 is a nullable int64
type NullInt64 struct {
	sql.NullInt64
}

// NullTime is a nullable time
type NullTime struct {
	sql.NullTime
}

// NullBool is a nullable bool
type NullBool struct {
	sql.NullBool
}

// NullFloat64 is a nullable float64
type NullFloat64 struct {
	sql.NullFloat64
}
