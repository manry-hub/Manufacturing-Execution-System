package config

import (
	"net/url"
	"os"
	"strings"
)

// Config holds runtime configuration for edge-go.
type Config struct {
	Port                 string
	DatabaseURL          string
	MQTTBrokerURL        string
	JWTSecret            string
	NestJSBridgeURL      string
	InternalBridgeSecret string
	EnablePprof          bool
}

// Load reads configuration from environment variables with safe local defaults.
func Load() Config {
	port := getEnv("EDGE_GO_PORT", "8080")
	dbURL := NormalizeSQLServerDSN(os.Getenv("DATABASE_URL"))
	mqttURL := getEnv("MQTT_BROKER_URL", "tcp://localhost:1883")
	jwtSecret := getEnv("JWT_SECRET", "mes-dev-secret")
	bridgeURL := getEnv("NESTJS_BRIDGE_URL", "http://localhost:3000/api/v1/telemetry/internal/broadcast")
	bridgeSecret := getEnv("INTERNAL_BRIDGE_SECRET", "mes-internal-bridge-secret")
	enablePprof := strings.EqualFold(os.Getenv("EDGE_GO_PPROF"), "true")

	return Config{
		Port:                 port,
		DatabaseURL:          dbURL,
		MQTTBrokerURL:        mqttURL,
		JWTSecret:            jwtSecret,
		NestJSBridgeURL:      bridgeURL,
		InternalBridgeSecret: bridgeSecret,
		EnablePprof:          enablePprof,
	}
}

// NormalizeSQLServerDSN converts Prisma's semicolon-delimited `sqlserver://host:port;user=...;password=...`
// into a standard `go-mssqldb` URL `sqlserver://user:password@host:port?database=...`.
func NormalizeSQLServerDSN(raw string) string {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "sqlserver://") || !strings.Contains(raw, ";") {
		return raw
	}

	rest := strings.TrimPrefix(raw, "sqlserver://")
	parts := strings.Split(rest, ";")
	hostPort := parts[0]

	var user, pass string
	query := url.Values{}

	for _, part := range parts[1:] {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.TrimSpace(kv[0])
		v := strings.TrimSpace(kv[1])
		switch strings.ToLower(k) {
		case "user", "user id":
			user = v
		case "password":
			pass = v
		case "trustservercertificate":
			query.Set("TrustServerCertificate", v)
		default:
			query.Set(k, v)
		}
	}

	u := &url.URL{
		Scheme:   "sqlserver",
		Host:     hostPort,
		RawQuery: query.Encode(),
	}
	if user != "" {
		u.User = url.UserPassword(user, pass)
	}
	return u.String()
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
