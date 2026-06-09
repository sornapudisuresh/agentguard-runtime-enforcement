package config

import (
	"os"
	"strings"
	"time"
)

type Config struct {
	Port                 string
	PostgresDSN          string
	JWTSecret            string
	AccessTokenTTL       time.Duration
	RefreshTokenTTL      time.Duration
	OPAURL               string
	TemporalHost         string
	TemporalNamespace    string
	TemporalTaskQueue    string
	VaultEncryptionKey   string
	OTELEnabled          bool
	OTELExporterEndpoint string
	OTELServiceName      string
	CORSAllowedOrigins   []string
}

func Load() Config {
	return Config{
		Port:                 envOrDefault("API_PORT", "8081"),
		PostgresDSN:          postgresDSN(),
		JWTSecret:            envOrDefault("JWT_SECRET", "dev-insecure-change-me"),
		AccessTokenTTL:       durationOrDefault("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTokenTTL:      durationOrDefault("JWT_REFRESH_TTL", 7*24*time.Hour),
		OPAURL:               envOrDefault("OPA_URL", "http://opa:8181"),
		TemporalHost:         envOrDefault("TEMPORAL_HOST", "temporal:7233"),
		TemporalNamespace:    envOrDefault("TEMPORAL_NAMESPACE", "default"),
		TemporalTaskQueue:    envOrDefault("TEMPORAL_TASK_QUEUE", "refund-approval"),
		VaultEncryptionKey:   envOrDefault("VAULT_ENCRYPTION_KEY", envOrDefault("JWT_SECRET", "dev-insecure-change-me")),
		OTELEnabled:          envOrDefault("OTEL_ENABLED", "true") == "true",
		OTELExporterEndpoint: envOrDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317"),
		OTELServiceName:      envOrDefault("OTEL_SERVICE_NAME", "agentguard-backend"),
		CORSAllowedOrigins:   csvOrDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3001"),
	}
}

func postgresDSN() string {
	host := envOrDefault("POSTGRES_HOST", "postgres")
	port := envOrDefault("POSTGRES_PORT", "5432")
	user := envOrDefault("POSTGRES_USER", "agentguard")
	pass := envOrDefault("POSTGRES_PASSWORD", "agentguard_dev_password")
	db := envOrDefault("POSTGRES_DB", "agentguard")
	return "postgres://" + user + ":" + pass + "@" + host + ":" + port + "/" + db + "?sslmode=disable"
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func csvOrDefault(key, fallback string) []string {
	raw := envOrDefault(key, fallback)
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func durationOrDefault(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
