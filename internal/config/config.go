package config

import (
	"os"
	"strconv"
)

type Config struct {
	Env         string
	Port        int
	DatabaseURL string
	JWTSecret   string
	AdminToken  string

	// Backup
	BackupDir      string
	BackupSchedule string

	// Webhook
	WebhookSecret string

	// SIEM
	SplunkURL   string
	SplunkToken string
	ELKURL      string

	// Syslog
	SyslogServer string
	SyslogPort   int

	// OpenTelemetry
	OTLPEndpoint string

	// Prometheus
	MetricsEnabled bool
	MetricsPath    string

	// Cluster
	ClusterSecret string
	NodeID        string
}

func Load() (*Config, error) {
	port, _ := strconv.Atoi(getEnv("PORT", "8443"))
	syslogPort, _ := strconv.Atoi(getEnv("SYSLOG_PORT", "514"))
	metricsEnabled, _ := strconv.ParseBool(getEnv("METRICS_ENABLED", "true"))

	return &Config{
		Env:         getEnv("ENV", "development"),
		Port:        port,
		DatabaseURL: getEnv("DATABASE_URL", "postgres://hitechcloud-vcwaf-ce:CHANGE_ME@postgres:5432/hitechcloud-vcwaf-ce?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "hitechcloud-vcwaf-secret-key"),
		AdminToken:  getEnv("ADMIN_TOKEN", ""),

		BackupDir:      getEnv("BACKUP_DIR", "/data/backups"),
		BackupSchedule: getEnv("BACKUP_SCHEDULE", "0 2 * * *"),

		WebhookSecret: getEnv("WEBHOOK_SECRET", "webhook-secret-key"),

		SplunkURL:   getEnv("SPLUNK_URL", ""),
		SplunkToken: getEnv("SPLUNK_TOKEN", ""),
		ELKURL:      getEnv("ELK_URL", ""),

		SyslogServer: getEnv("SYSLOG_SERVER", ""),
		SyslogPort:   syslogPort,

		OTLPEndpoint: getEnv("OTLP_ENDPOINT", ""),

		MetricsEnabled: metricsEnabled,
		MetricsPath:    getEnv("METRICS_PATH", "/metrics"),

		ClusterSecret: getEnv("CLUSTER_SECRET", "cluster-secret-key"),
		NodeID:        getEnv("NODE_ID", "node-1"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
