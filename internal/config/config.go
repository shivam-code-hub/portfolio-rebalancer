package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppName string
	AppEnv  string
	AppPort string

	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresSSLMode  string

	JWTSecret                string
	JWTAccessTokenTTLMinutes int

	NATSURL               string
	NATSStreamName        string
	NATSRebalanceSubject  string
	NATSRebalanceConsumer string
	NATSStreamReplicas    int

	EnableAsyncRebalance bool
}

func Load() (*Config, error) {
	cfg := &Config{
		AppName: getEnv("APP_NAME", "portfolio-rebalancer"),
		AppEnv:  getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),

		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:     getEnv("POSTGRES_USER", "postgres"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "postgres"),
		PostgresDB:       getEnv("POSTGRES_DB", "portfolio_rebalancer"),
		PostgresSSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),

		JWTSecret: getEnv("JWT_SECRET", ""),
		NATSURL:   getEnv("NATS_URL", "nats://localhost:4222"),

		NATSStreamName:        getEnv("NATS_STREAM_NAME", "REBALANCE_EVENTS"),
		NATSRebalanceSubject:  getEnv("NATS_REBALANCE_SUBJECT", "portfolio.rebalance.requested"),
		NATSRebalanceConsumer: getEnv("NATS_REBALANCE_CONSUMER", "rebalance-worker"),
	}

	natsReplicas, err := strconv.Atoi(getEnv("NATS_STREAM_REPLICAS", "1"))
	if err != nil || natsReplicas < 1 {
		return nil, fmt.Errorf("invalid NATS_STREAM_REPLICAS: must be a positive integer")
	}
	cfg.NATSStreamReplicas = natsReplicas

	jwtTTL, err := strconv.Atoi(getEnv("JWT_ACCESS_TOKEN_TTL_MINUTES", "60"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_ACCESS_TOKEN_TTL_MINUTES: %w", err)
	}
	cfg.JWTAccessTokenTTLMinutes = jwtTTL

	enableAsync, err := strconv.ParseBool(getEnv("ENABLE_ASYNC_REBALANCE", "true"))
	if err != nil {
		return nil, fmt.Errorf("invalid ENABLE_ASYNC_REBALANCE: %w", err)
	}
	cfg.EnableAsyncRebalance = enableAsync

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.PostgresUser,
		c.PostgresPassword,
		c.PostgresHost,
		c.PostgresPort,
		c.PostgresDB,
		c.PostgresSSLMode,
	)
}

func getEnv(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.JWTSecret) == "" {
		return fmt.Errorf("JWT_SECRET must be set and non-empty")
	}

	if len(c.JWTSecret) < 16 {
		return fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}

	return nil
}
