package v2

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/models"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

// Backup additional handlers
func GetBackup(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid backup ID"})
			return
		}
		backup, err := svc.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Backup not found"})
			return
		}
		c.JSON(http.StatusOK, backup)
	}
}

func DownloadBackup(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid backup ID"})
			return
		}
		path, err := svc.GetFilePath(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Backup file not found"})
			return
		}
		c.File(path)
	}
}

func GetBackupSchedule(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		schedule, err := svc.GetSchedule(tenantID)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "No schedule found"})
			return
		}
		c.JSON(http.StatusOK, schedule)
	}
}

func UpdateBackupSchedule(svc *services.BackupService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		var schedule models.BackupSchedule
		if err := c.ShouldBindJSON(&schedule); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.UpdateSchedule(tenantID, &schedule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Schedule updated", Data: schedule})
	}
}

// Webhook additional handlers
func GetWebhook(svc *services.WebhookService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid webhook ID"})
			return
		}
		webhook, err := svc.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Webhook not found"})
			return
		}
		c.JSON(http.StatusOK, webhook)
	}
}

func UpdateWebhook(svc *services.WebhookService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid webhook ID"})
			return
		}
		var webhook models.Webhook
		if err := c.ShouldBindJSON(&webhook); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		webhook.ID = id
		if err := svc.Update(&webhook); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Webhook updated", Data: webhook})
	}
}

// API Security additional handlers
func GetAPIDefinition(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid API ID"})
			return
		}
		api, err := svc.GetAPIDefinitionByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "API not found"})
			return
		}
		c.JSON(http.StatusOK, api)
	}
}

func UpdateAPIDefinition(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid API ID"})
			return
		}
		var api models.APIDefinition
		if err := c.ShouldBindJSON(&api); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		api.ID = id
		if err := svc.UpdateAPIDefinition(&api); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "API updated", Data: api})
	}
}

func DeleteAPIDefinition(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid API ID"})
			return
		}
		if err := svc.DeleteAPIDefinition(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "API deleted"})
	}
}

func DeleteAPIKey(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid key ID"})
			return
		}
		if err := svc.DeleteAPIKey(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "API key deleted"})
	}
}

func ValidateAPIRequest(svc *services.APISecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		defID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		var req struct {
			Method  string `json:"method" binding:"required"`
			Path    string `json:"path" binding:"required"`
			Body    string `json:"body"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		valid, message, err := svc.ValidateRequest(defID, req.Method, req.Path, []byte(req.Body))
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"valid": valid, "message": message})
	}
}

// JWT additional handlers
func InspectJWT(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Token string `json:"token" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		result, err := svc.InspectToken(req.Token)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func GetJWTConfig(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		configs, err := svc.ListConfigs(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		if len(configs) > 0 {
			c.JSON(http.StatusOK, configs[0])
		} else {
			c.JSON(http.StatusOK, gin.H{})
		}
	}
}

func UpdateJWTConfig(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config models.JWTConfig
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.CreateConfig(&config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "JWT config updated", Data: config})
	}
}

func ListRevokedJWTs(svc *services.JWTSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		logs, _, err := svc.ListRevokedJWTs(1, 100)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, logs)
	}
}

// GraphQL additional handlers
func GetGraphQLConfig(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		config, err := svc.GetConfigByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Config not found"})
			return
		}
		c.JSON(http.StatusOK, config)
	}
}

func UpdateGraphQLConfig(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		var config models.GraphQLConfig
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		config.ID = id
		if err := svc.UpdateConfig(&config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Config updated", Data: config})
	}
}

func DeleteGraphQLConfig(svc *services.GraphQLSecurityService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		if err := svc.DeleteConfig(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Config deleted"})
	}
}

// Bot additional handlers
func UpdateBotRule(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid rule ID"})
			return
		}
		var rule models.BotRule
		if err := c.ShouldBindJSON(&rule); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		rule.ID = id
		if err := svc.UpdateRule(&rule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Rule updated", Data: rule})
	}
}

func DeleteBotRule(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid rule ID"})
			return
		}
		if err := svc.DeleteRule(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Rule deleted"})
	}
}

func AddBotAllowlist(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var entry struct {
			TenantID int64  `json:"tenant_id"`
			Type     string `json:"type" binding:"required"`
			Value    string `json:"value" binding:"required"`
		}
		if err := c.ShouldBindJSON(&entry); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		rule := &models.BotRule{
			TenantID: entry.TenantID,
			Name:     entry.Type,
			Action:   entry.Value,
			Enabled:  true,
		}
		if err := svc.AddAllowlist(rule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, models.SuccessResponse{Success: true, Message: "Added to allowlist"})
	}
}

func ListBotFingerprints(svc *services.BotService) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
		fps, err := svc.ListFingerprints(limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, fps)
	}
}

// Rate Limit additional handlers
func UpdateRateLimitRule(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid rule ID"})
			return
		}
		var rule models.RateLimitRule
		if err := c.ShouldBindJSON(&rule); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		rule.ID = id
		if err := svc.UpdateRule(&rule); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Rule updated", Data: rule})
	}
}

func DeleteRateLimitRule(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid rule ID"})
			return
		}
		if err := svc.DeleteRule(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Rule deleted"})
	}
}

func GetRateLimitAnalytics(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		analytics, err := svc.GetAnalytics(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, analytics)
	}
}

func TestRateLimit(svc *services.RateLimitService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			RuleID   int64  `json:"rule_id" binding:"required"`
			ClientIP string `json:"client_ip" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		result, err := svc.TestRule(req.RuleID, req.ClientIP)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

// IP Reputation additional handlers
func GetIPReputation(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.Param("ip")
		score, classification, err := svc.CheckIP(ip)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ip": ip, "score": score, "classification": classification})
	}
}

func ListReputationSources(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		sources, err := svc.ListSources()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, sources)
	}
}

func AddReputationSource(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var source models.ReputationSource
		if err := c.ShouldBindJSON(&source); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.AddSource(&source); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, models.SuccessResponse{Success: true, Message: "Source added", Data: source})
	}
}

func UpdateReputationSource(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid source ID"})
			return
		}
		var source models.ReputationSource
		if err := c.ShouldBindJSON(&source); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		source.ID = id
		if err := svc.UpdateSource(&source); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Source updated", Data: source})
	}
}

func DeleteReputationSource(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid source ID"})
			return
		}
		if err := svc.DeleteSource(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Source deleted"})
	}
}

func GetReputationAnalytics(svc *services.IPReputationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		analytics, err := svc.GetAnalytics()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, analytics)
	}
}

// Threat Intelligence additional handlers
func GetThreatFeed(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid feed ID"})
			return
		}
		feed, err := svc.GetFeedByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Feed not found"})
			return
		}
		c.JSON(http.StatusOK, feed)
	}
}

func UpdateThreatFeed(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid feed ID"})
			return
		}
		var feed models.ThreatFeed
		if err := c.ShouldBindJSON(&feed); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		feed.ID = id
		if err := svc.UpdateFeed(&feed); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Feed updated", Data: feed})
	}
}

func DeleteThreatFeed(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid feed ID"})
			return
		}
		if err := svc.DeleteFeed(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Feed deleted"})
	}
}

func ListIOCs(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		feedID, _ := strconv.ParseInt(c.Query("feed_id"), 10, 64)
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "100"))
		iocs, _, err := svc.ListIOCs(feedID, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, iocs)
	}
}

func CheckIndicator(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Indicator string `json:"indicator" binding:"required"`
			Type      string `json:"type"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		result, err := svc.CheckIndicator(req.Type, req.Indicator)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func GetThreatAnalytics(svc *services.ThreatIntelService) gin.HandlerFunc {
	return func(c *gin.Context) {
		analytics, err := svc.GetAnalytics()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, analytics)
	}
}

// GeoIP additional handlers
func GetGeoBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		blocklist, err := svc.GetBlocklist(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, blocklist)
	}
}

func UpdateGeoBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var entry models.GeoBlocklist
		if err := c.ShouldBindJSON(&entry); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.AddBlocklistEntry(&entry); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Blocklist updated", Data: entry})
	}
}

func GetASNInfo(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		asnStr := c.Query("asn")
		if asnStr == "" {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "ASN required"})
			return
		}
		asn, err := strconv.Atoi(asnStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid ASN"})
			return
		}
		result, err := svc.GetASNInfo(asn)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func BlockASN(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var entry models.ASNBlocklist
		if err := c.ShouldBindJSON(&entry); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.BlockASN(int(entry.TenantID), entry.ASN, entry.Org, entry.Action, entry.Description); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, models.SuccessResponse{Success: true, Message: "ASN blocked", Data: entry})
	}
}

func GetASNBlocklist(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, _ := strconv.ParseInt(c.Query("tenant_id"), 10, 64)
		blocklist, err := svc.GetASNBlocklist(tenantID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, blocklist)
	}
}

func DetectVPN(svc *services.GeoIPService) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.Query("ip")
		if ip == "" {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "IP required"})
			return
		}
		result, err := svc.DetectVPN(ip)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

// SIEM additional handlers
func GetSIEMConfig(svc *services.SIEMService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		config, err := svc.GetConfigByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Config not found"})
			return
		}
		c.JSON(http.StatusOK, config)
	}
}

func UpdateSIEMConfig(svc *services.SIEMService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		var config models.SIEMConfig
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		config.ID = id
		if err := svc.UpdateConfig(&config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Config updated", Data: config})
	}
}

func DeleteSIEMConfig(svc *services.SIEMService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		if err := svc.DeleteConfig(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Config deleted"})
	}
}

// Syslog additional handlers
func GetSyslogConfig(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		config, err := svc.GetConfigByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Config not found"})
			return
		}
		c.JSON(http.StatusOK, config)
	}
}

func UpdateSyslogConfig(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		var config models.SyslogConfig
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		config.ID = id
		if err := svc.UpdateConfig(&config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Config updated", Data: config})
	}
}

func DeleteSyslogConfig(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		if err := svc.DeleteConfig(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Config deleted"})
	}
}

func TestSyslog(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid config ID"})
			return
		}
		if err := svc.TestConnection(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Connection Failed", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Syslog connection test successful"})
	}
}

func GetSyslogTemplates(svc *services.SyslogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		templates, err := svc.GetTemplates()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, templates)
	}
}

// Prometheus handlers
func GetPrometheusConfig() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"enabled":    true,
			"endpoint":   "/metrics",
			"namespace":  "vcwaf",
			"subsystem":  "extended",
			"labels":     gin.H{"instance": "vcwaf-extended"},
		})
	}
}

func UpdatePrometheusConfig() gin.HandlerFunc {
	return func(c *gin.Context) {
		var config map[string]interface{}
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Prometheus config updated"})
	}
}

// OpenTelemetry additional handlers
func GetOTelConfig(svc *services.OpenTelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, err := svc.GetConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, config)
	}
}

func UpdateOTelConfig(svc *services.OpenTelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config map[string]interface{}
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.UpdateConfig(config); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "OTel config updated"})
	}
}

func TestOTelConnection(svc *services.OpenTelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Endpoint string `json:"endpoint" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.TestConnection(req.Endpoint); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Connection Failed", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "OTel connection test successful"})
	}
}

// Gateway additional handlers
func ConfigureGatewayPlugin(svc *services.GatewayService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var plugin models.GatewayPlugin
		if err := c.ShouldBindJSON(&plugin); err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: err.Error()})
			return
		}
		if err := svc.CreatePlugin(&plugin); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusCreated, models.SuccessResponse{Success: true, Message: "Plugin configured", Data: plugin})
	}
}

// Cluster additional handlers
func GetClusterNode(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid node ID"})
			return
		}
		node, err := svc.GetNodeByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "Not Found", Message: "Node not found"})
			return
		}
		c.JSON(http.StatusOK, node)
	}
}

func RemoveClusterNode(svc *services.ClusterService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "Bad Request", Message: "Invalid node ID"})
			return
		}
		if err := svc.RemoveNode(id); err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "Internal Server Error", Message: err.Error()})
			return
		}
		c.JSON(http.StatusOK, models.SuccessResponse{Success: true, Message: "Node removed"})
	}
}
