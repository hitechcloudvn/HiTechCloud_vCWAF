package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
)

// WebhookService handles webhook operations
type WebhookService struct {
	db *sqlx.DB
}

// NewWebhookService creates a new WebhookService
func NewWebhookService(db *sqlx.DB) *WebhookService {
	return &WebhookService{db: db}
}

// Create creates a new webhook
func (s *WebhookService) Create(webhook *models.Webhook) error {
	query := `
		INSERT INTO webhooks (tenant_id, name, url, secret, events, headers, retry_count, retry_delay, timeout, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id
	`

	err := s.db.QueryRow(query,
		webhook.TenantID,
		webhook.Name,
		webhook.URL,
		webhook.Secret,
		webhook.Events,
		webhook.Headers,
		webhook.RetryCount,
		webhook.RetryDelay,
		webhook.Timeout,
		webhook.Enabled,
		time.Now(),
		time.Now(),
	).Scan(&webhook.ID)

	return err
}

// GetByID gets a webhook by ID
func (s *WebhookService) GetByID(id int64) (*models.Webhook, error) {
	webhook := &models.Webhook{}
	query := `SELECT * FROM webhooks WHERE id = $1`
	err := s.db.Get(webhook, query, id)
	return webhook, err
}

// List lists all webhooks for a tenant
func (s *WebhookService) List(tenantID int64) ([]models.Webhook, error) {
	var webhooks []models.Webhook
	query := `SELECT * FROM webhooks WHERE tenant_id = $1 ORDER BY created_at DESC`
	err := s.db.Select(&webhooks, query, tenantID)
	return webhooks, err
}

// Update updates a webhook
func (s *WebhookService) Update(webhook *models.Webhook) error {
	query := `
		UPDATE webhooks
		SET name = $1, url = $2, secret = $3, events = $4, headers = $5, retry_count = $6, retry_delay = $7, timeout = $8, enabled = $9, updated_at = $10
		WHERE id = $11
	`

	_, err := s.db.Exec(query,
		webhook.Name,
		webhook.URL,
		webhook.Secret,
		webhook.Events,
		webhook.Headers,
		webhook.RetryCount,
		webhook.RetryDelay,
		webhook.Timeout,
		webhook.Enabled,
		time.Now(),
		webhook.ID,
	)

	return err
}

// Delete deletes a webhook
func (s *WebhookService) Delete(id int64) error {
	query := `DELETE FROM webhooks WHERE id = $1`
	_, err := s.db.Exec(query, id)
	return err
}

// Test sends a test webhook
func (s *WebhookService) Test(id int64) error {
	webhook, err := s.GetByID(id)
	if err != nil {
		return err
	}

	testPayload := map[string]interface{}{
		"event": "test",
		"data": map[string]interface{}{
			"message": "This is a test webhook from HiTechCloud vCWAF",
			"time":    time.Now().Format(time.RFC3339),
		},
	}

	return s.sendWebhook(webhook, "test", testPayload)
}

// Send sends a webhook for an event
func (s *WebhookService) Send(tenantID int64, eventType string, payload interface{}) error {
	var webhooks []models.Webhook
	query := `SELECT * FROM webhooks WHERE tenant_id = $1 AND enabled = true`
	err := s.db.Select(&webhooks, query, tenantID)
	if err != nil {
		return err
	}

	for _, webhook := range webhooks {
		// Check if webhook listens to this event
		var events []string
		json.Unmarshal(webhook.Events, &events)
		if !contains(events, eventType) && !contains(events, "*") {
			continue
		}

		go s.sendWebhook(&webhook, eventType, payload)
	}

	return nil
}

// GetLogs gets webhook delivery logs
func (s *WebhookService) GetLogs(webhookID int64, limit int) ([]models.WebhookLog, error) {
	var logs []models.WebhookLog
	query := `SELECT * FROM webhook_logs WHERE webhook_id = $1 ORDER BY created_at DESC LIMIT $2`
	err := s.db.Select(&logs, query, webhookID, limit)
	return logs, err
}

func (s *WebhookService) sendWebhook(webhook *models.Webhook, eventType string, payload interface{}) error {
	body := map[string]interface{}{
		"event":     eventType,
		"timestamp": time.Now().Format(time.RFC3339),
		"data":      payload,
	}

	jsonBody, _ := json.Marshal(body)

	// Create HMAC signature
	signature := ""
	if webhook.Secret != "" {
		mac := hmac.New(sha256.New, []byte(webhook.Secret))
		mac.Write(jsonBody)
		signature = hex.EncodeToString(mac.Sum(nil))
	}

	// Send request
	req, _ := http.NewRequest("POST", webhook.URL, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", eventType)
	req.Header.Set("X-Webhook-Signature", signature)

	client := &http.Client{Timeout: time.Duration(webhook.Timeout) * time.Second}
	resp, err := client.Do(req)

	// Log the delivery
	log := &models.WebhookLog{
		WebhookID: webhook.ID,
		EventType: eventType,
		Payload:   jsonBody,
		Attempt:   1,
		CreatedAt: time.Now(),
	}

	if err != nil {
		log.Error = err.Error()
		log.ResponseCode = 0
	} else {
		log.ResponseCode = resp.StatusCode
	}

	// Save log
	query := `
		INSERT INTO webhook_logs (webhook_id, event_type, payload, response_code, response_body, error, attempt, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	s.db.Exec(query, log.WebhookID, log.EventType, log.Payload, log.ResponseCode, log.ResponseBody, log.Error, log.Attempt, log.CreatedAt)

	return err
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
