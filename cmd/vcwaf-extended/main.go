package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/api/middleware"
	v2 "github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/api/v2"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/config"
	"github.com/hitechcloudvn/HiTechCloud_vCWAF/internal/services"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to PostgreSQL
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize services
	tenantSvc := services.NewTenantService(db)
	backupSvc := services.NewBackupService(db, cfg)
	webhookSvc := services.NewWebhookService(db)
	threatSvc := services.NewThreatIntelService(db)
	ipRepSvc := services.NewIPReputationService(db)
	geoIPSvc := services.NewGeoIPService(db)
	rateLimitSvc := services.NewRateLimitService(db)
	botSvc := services.NewBotService(db)
	apiSecSvc := services.NewAPISecurityService(db)
	jwtSvc := services.NewJWTSecurityService(db)
	graphqlSvc := services.NewGraphQLSecurityService(db)
	siemSvc := services.NewSIEMService(db)
	syslogSvc := services.NewSyslogService(db)
	otelSvc := services.NewOpenTelemetryService(db)
	gatewaySvc := services.NewGatewayService(db)
	clusterSvc := services.NewClusterService(db)

	// Setup Gin router
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Middleware
	r.Use(middleware.CORS())
	r.Use(middleware.RequestID())
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.TenantContext(tenantSvc))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "version": "1.0.0"})
	})

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v2 routes
	apiV2 := r.Group("/api/v2")
	{
		// Multi-Tenant
		tenants := apiV2.Group("/tenants")
		tenants.Use(middleware.Auth(cfg))
		{
			tenants.POST("", v2.CreateTenant(tenantSvc))
			tenants.GET("", v2.ListTenants(tenantSvc))
			tenants.GET("/:id", v2.GetTenant(tenantSvc))
			tenants.PUT("/:id", v2.UpdateTenant(tenantSvc))
			tenants.DELETE("/:id", v2.DeleteTenant(tenantSvc))
			tenants.POST("/:id/users", v2.AddTenantUser(tenantSvc))
			tenants.GET("/:id/users", v2.ListTenantUsers(tenantSvc))
			tenants.GET("/:id/sites", v2.ListTenantSites(tenantSvc))
		}

		// Backup/Restore
		backups := apiV2.Group("/backups")
		backups.Use(middleware.Auth(cfg))
		{
			backups.POST("", v2.CreateBackup(backupSvc))
			backups.GET("", v2.ListBackups(backupSvc))
			backups.GET("/:id", v2.GetBackup(backupSvc))
			backups.GET("/:id/download", v2.DownloadBackup(backupSvc))
			backups.POST("/:id/restore", v2.RestoreBackup(backupSvc))
			backups.DELETE("/:id", v2.DeleteBackup(backupSvc))
			backups.GET("/schedule", v2.GetBackupSchedule(backupSvc))
			backups.PUT("/schedule", v2.UpdateBackupSchedule(backupSvc))
		}

		// Webhooks
		webhooks := apiV2.Group("/webhooks")
		webhooks.Use(middleware.Auth(cfg))
		{
			webhooks.POST("", v2.CreateWebhook(webhookSvc))
			webhooks.GET("", v2.ListWebhooks(webhookSvc))
			webhooks.GET("/:id", v2.GetWebhook(webhookSvc))
			webhooks.PUT("/:id", v2.UpdateWebhook(webhookSvc))
			webhooks.DELETE("/:id", v2.DeleteWebhook(webhookSvc))
			webhooks.POST("/:id/test", v2.TestWebhook(webhookSvc))
			webhooks.GET("/:id/logs", v2.GetWebhookLogs(webhookSvc))
		}

		// API Security
		apiSec := apiV2.Group("/api-security")
		apiSec.Use(middleware.Auth(cfg))
		{
			apiSec.POST("/definitions", v2.CreateAPIDefinition(apiSecSvc))
			apiSec.GET("/definitions", v2.ListAPIDefinitions(apiSecSvc))
			apiSec.GET("/definitions/:id", v2.GetAPIDefinition(apiSecSvc))
			apiSec.PUT("/definitions/:id", v2.UpdateAPIDefinition(apiSecSvc))
			apiSec.DELETE("/definitions/:id", v2.DeleteAPIDefinition(apiSecSvc))
			apiSec.POST("/keys", v2.CreateAPIKey(apiSecSvc))
			apiSec.GET("/keys", v2.ListAPIKeys(apiSecSvc))
			apiSec.DELETE("/keys/:id", v2.DeleteAPIKey(apiSecSvc))
			apiSec.POST("/validate", v2.ValidateAPIRequest(apiSecSvc))
		}

		// JWT Security
		jwt := apiV2.Group("/jwt")
		jwt.Use(middleware.Auth(cfg))
		{
			jwt.POST("/validate", v2.ValidateJWT(jwtSvc))
			jwt.POST("/inspect", v2.InspectJWT(jwtSvc))
			jwt.POST("/revoke", v2.RevokeJWT(jwtSvc))
			jwt.GET("/config", v2.GetJWTConfig(jwtSvc))
			jwt.PUT("/config", v2.UpdateJWTConfig(jwtSvc))
			jwt.GET("/revoked", v2.ListRevokedJWTs(jwtSvc))
		}

		// GraphQL Security
		graphql := apiV2.Group("/graphql")
		graphql.Use(middleware.Auth(cfg))
		{
			graphql.POST("/config", v2.CreateGraphQLConfig(graphqlSvc))
			graphql.GET("/config", v2.ListGraphQLConfigs(graphqlSvc))
			graphql.GET("/config/:id", v2.GetGraphQLConfig(graphqlSvc))
			graphql.PUT("/config/:id", v2.UpdateGraphQLConfig(graphqlSvc))
			graphql.DELETE("/config/:id", v2.DeleteGraphQLConfig(graphqlSvc))
			graphql.POST("/analyze", v2.AnalyzeGraphQLQuery(graphqlSvc))
			graphql.GET("/logs", v2.GetGraphQLLogs(graphqlSvc))
		}

		// Bot Management
		bot := apiV2.Group("/bot")
		bot.Use(middleware.Auth(cfg))
		{
			bot.POST("/rules", v2.CreateBotRule(botSvc))
			bot.GET("/rules", v2.ListBotRules(botSvc))
			bot.PUT("/rules/:id", v2.UpdateBotRule(botSvc))
			bot.DELETE("/rules/:id", v2.DeleteBotRule(botSvc))
			bot.GET("/analytics", v2.GetBotAnalytics(botSvc))
			bot.POST("/allowlist", v2.AddBotAllowlist(botSvc))
			bot.GET("/allowlist", v2.ListBotAllowlist(botSvc))
			bot.GET("/fingerprints", v2.ListBotFingerprints(botSvc))
		}

		// Rate Limiting
		rateLimit := apiV2.Group("/rate-limit")
		rateLimit.Use(middleware.Auth(cfg))
		{
			rateLimit.POST("/rules", v2.CreateRateLimitRule(rateLimitSvc))
			rateLimit.GET("/rules", v2.ListRateLimitRules(rateLimitSvc))
			rateLimit.PUT("/rules/:id", v2.UpdateRateLimitRule(rateLimitSvc))
			rateLimit.DELETE("/rules/:id", v2.DeleteRateLimitRule(rateLimitSvc))
			rateLimit.GET("/analytics", v2.GetRateLimitAnalytics(rateLimitSvc))
			rateLimit.POST("/test", v2.TestRateLimit(rateLimitSvc))
		}

		// IP Reputation
		ipRep := apiV2.Group("/ip-reputation")
		ipRep.Use(middleware.Auth(cfg))
		{
			ipRep.GET("/:ip", v2.GetIPReputation(ipRepSvc))
			ipRep.POST("/check", v2.CheckIPReputation(ipRepSvc))
			ipRep.GET("/sources", v2.ListReputationSources(ipRepSvc))
			ipRep.POST("/sources", v2.AddReputationSource(ipRepSvc))
			ipRep.PUT("/sources/:id", v2.UpdateReputationSource(ipRepSvc))
			ipRep.DELETE("/sources/:id", v2.DeleteReputationSource(ipRepSvc))
			ipRep.GET("/analytics", v2.GetReputationAnalytics(ipRepSvc))
		}

		// Threat Intelligence
		threatIntel := apiV2.Group("/threat-intel")
		threatIntel.Use(middleware.Auth(cfg))
		{
			threatIntel.POST("/feeds", v2.CreateThreatFeed(threatSvc))
			threatIntel.GET("/feeds", v2.ListThreatFeeds(threatSvc))
			threatIntel.GET("/feeds/:id", v2.GetThreatFeed(threatSvc))
			threatIntel.PUT("/feeds/:id", v2.UpdateThreatFeed(threatSvc))
			threatIntel.DELETE("/feeds/:id", v2.DeleteThreatFeed(threatSvc))
			threatIntel.POST("/feeds/:id/sync", v2.SyncThreatFeed(threatSvc))
			threatIntel.GET("/iocs", v2.ListIOCs(threatSvc))
			threatIntel.POST("/check", v2.CheckIndicator(threatSvc))
			threatIntel.GET("/analytics", v2.GetThreatAnalytics(threatSvc))
		}

		// GeoIP Intelligence
		geoip := apiV2.Group("/geoip")
		geoip.Use(middleware.Auth(cfg))
		{
			geoip.GET("/blocklist", v2.GetGeoBlocklist(geoIPSvc))
			geoip.POST("/blocklist", v2.UpdateGeoBlocklist(geoIPSvc))
			geoip.GET("/asn", v2.GetASNInfo(geoIPSvc))
			geoip.POST("/asn/block", v2.BlockASN(geoIPSvc))
			geoip.GET("/asn/blocklist", v2.GetASNBlocklist(geoIPSvc))
			geoip.GET("/analytics", v2.GetGeoAnalytics(geoIPSvc))
			geoip.GET("/vpn-detect", v2.DetectVPN(geoIPSvc))
		}

		// SIEM Integration
		siem := apiV2.Group("/siem")
		siem.Use(middleware.Auth(cfg))
		{
			siem.POST("/config", v2.CreateSIEMConfig(siemSvc))
			siem.GET("/config", v2.ListSIEMConfigs(siemSvc))
			siem.GET("/config/:id", v2.GetSIEMConfig(siemSvc))
			siem.PUT("/config/:id", v2.UpdateSIEMConfig(siemSvc))
			siem.DELETE("/config/:id", v2.DeleteSIEMConfig(siemSvc))
			siem.POST("/test", v2.TestSIEMConnection(siemSvc))
			siem.GET("/logs", v2.GetSIEMLogs(siemSvc))
		}

		// Syslog Integration
		syslog := apiV2.Group("/syslog")
		syslog.Use(middleware.Auth(cfg))
		{
			syslog.POST("/config", v2.CreateSyslogConfig(syslogSvc))
			syslog.GET("/config", v2.ListSyslogConfigs(syslogSvc))
			syslog.GET("/config/:id", v2.GetSyslogConfig(syslogSvc))
			syslog.PUT("/config/:id", v2.UpdateSyslogConfig(syslogSvc))
			syslog.DELETE("/config/:id", v2.DeleteSyslogConfig(syslogSvc))
			syslog.POST("/test", v2.TestSyslog(syslogSvc))
			syslog.GET("/templates", v2.GetSyslogTemplates(syslogSvc))
		}

		// Prometheus
		prometheus := apiV2.Group("/prometheus")
		prometheus.Use(middleware.Auth(cfg))
		{
			prometheus.GET("/config", v2.GetPrometheusConfig())
			prometheus.PUT("/config", v2.UpdatePrometheusConfig())
		}

		// OpenTelemetry
		otel := apiV2.Group("/otel")
		otel.Use(middleware.Auth(cfg))
		{
			otel.GET("/config", v2.GetOTelConfig(otelSvc))
			otel.PUT("/config", v2.UpdateOTelConfig(otelSvc))
			otel.POST("/test", v2.TestOTelConnection(otelSvc))
		}

		// API Gateway
		gateway := apiV2.Group("/gateway")
		gateway.Use(middleware.Auth(cfg))
		{
			gateway.POST("/routes", v2.CreateGatewayRoute(gatewaySvc))
			gateway.GET("/routes", v2.ListGatewayRoutes(gatewaySvc))
			gateway.GET("/routes/:id", v2.GetGatewayRoute(gatewaySvc))
			gateway.PUT("/routes/:id", v2.UpdateGatewayRoute(gatewaySvc))
			gateway.DELETE("/routes/:id", v2.DeleteGatewayRoute(gatewaySvc))
			gateway.POST("/consumers", v2.CreateGatewayConsumer(gatewaySvc))
			gateway.GET("/consumers", v2.ListGatewayConsumers(gatewaySvc))
			gateway.POST("/plugins", v2.ConfigureGatewayPlugin(gatewaySvc))
			gateway.GET("/plugins", v2.ListGatewayPlugins(gatewaySvc))
			gateway.GET("/analytics", v2.GetGatewayAnalytics(gatewaySvc))
		}

		// Cluster / HA
		cluster := apiV2.Group("/cluster")
		cluster.Use(middleware.Auth(cfg))
		{
			cluster.POST("/nodes", v2.AddClusterNode(clusterSvc))
			cluster.GET("/nodes", v2.ListClusterNodes(clusterSvc))
			cluster.GET("/nodes/:id", v2.GetClusterNode(clusterSvc))
			cluster.DELETE("/nodes/:id", v2.RemoveClusterNode(clusterSvc))
			cluster.GET("/health", v2.GetClusterHealth(clusterSvc))
			cluster.POST("/sync", v2.ForceClusterSync(clusterSvc))
			cluster.GET("/status", v2.GetClusterStatus(clusterSvc))
		}
	}

	// Start server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Starting HiTechCloud vCWAF Extended Service on port %d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func runMigrations(db *sqlx.DB) error {
	// Read migration files from migrations directory
	migrationFiles, err := os.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Create migrations table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Apply pending migrations
	for _, file := range migrationFiles {
		if file.IsDir() {
			continue
		}

		// Check if migration already applied
		var count int
		err := db.Get(&count, "SELECT COUNT(*) FROM schema_migrations WHERE version = $1", file.Name())
		if err != nil {
			return fmt.Errorf("failed to check migration status: %w", err)
		}

		if count > 0 {
			continue
		}

		// Read and execute migration
		content, err := os.ReadFile(fmt.Sprintf("migrations/%s", file.Name()))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file.Name(), err)
		}

		_, err = db.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file.Name(), err)
		}

		// Record migration
		_, err = db.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", file.Name())
		if err != nil {
			return fmt.Errorf("failed to record migration %s: %w", file.Name(), err)
		}

		log.Printf("Applied migration: %s", file.Name())
	}

	return nil
}
