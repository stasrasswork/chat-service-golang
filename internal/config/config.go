package config

import (
	postgres "chat_service/internal/repository"
	"chat_service/pkg/logger"
	"context"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const (
	DefaultGRPCPort    = 50051
	DefaultHTTPPort    = 8080
	DefaultHTTPTimeout = 30 * time.Second
	DefaultDBPort      = 5432
	DefaultRedisAddr   = "localhost:6379"
	DefaultRedisDB     = 0
	DefaultCacheTTL    = 1 * time.Hour
)

type Config struct {
	Environment string        `env:"ENV" env-default:"development"`
	HTTPPort    int           `env:"PORT" env-default:"8080"`
	HTTPTimeout time.Duration `env:"HTTP_TIMEOUT" env-default:"30s"`
	GRPCPort    int           `env:"GRPC_PORT" env-default:"50051"`
	RedisAddr   string        `env:"REDIS_ADDR" env-default:"localhost:6379"`
	RedisPassword string      `env:"REDIS_PASSWORD" env-default:""`
	RedisDB     int           `env:"REDIS_DB" env-default:"0"`
	CacheTTL    time.Duration `env:"CACHE_TTL" env-default:"1h"`
	postgres.Config
}

func New(ctx context.Context) (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Environment:  getEnv("ENV", "development"),
		HTTPPort:     getEnvAsInt("PORT", DefaultHTTPPort),
		HTTPTimeout:  getEnvAsDuration("HTTP_TIMEOUT", DefaultHTTPTimeout),
		GRPCPort:     getEnvAsInt("GRPC_PORT", DefaultGRPCPort),
		RedisAddr:    getEnv("REDIS_ADDR", DefaultRedisAddr),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:      getEnvAsInt("REDIS_DB", DefaultRedisDB),
		CacheTTL:     getEnvAsDuration("CACHE_TTL", DefaultCacheTTL),
		Config: postgres.Config{
			Username: getEnv("POSTGRES_USER", "postgres"),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     strconv.Itoa(getEnvAsInt("POSTGRES_PORT", DefaultDBPort)),
			DbName:   getEnv("POSTGRES_DB", "postgres"),
		},
	}

	logger.GetLoggerFromContext(ctx).Info(ctx, "Configuration loaded",
		"env", cfg.Environment,
		"http_port", cfg.HTTPPort,
		"grpc_port", cfg.GRPCPort,
		"db_host", cfg.Host,
		"db_name", cfg.DbName,
		"redis_addr", cfg.RedisAddr,
		"redis_db", cfg.RedisDB,
	)

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}

	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return i
}

func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}

	d, err := time.ParseDuration(val)
	if err != nil {
		return defaultVal
	}
	return d
}
