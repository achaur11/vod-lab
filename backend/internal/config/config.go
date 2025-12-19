package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type ServiceName string

const (
	ServiceAPI    ServiceName = "api"
	ServiceWorker ServiceName = "worker"
)

type HTTP struct {
	Port int
}

type Postgres struct {
	DSN string
}

type Redis struct {
	Addr string
}

type MinIO struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

type Config struct {
	Service ServiceName
	HTTP    HTTP
	PG      Postgres
	Redis   Redis
	MinIO   MinIO

	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	var cfg Config

	service, err := parseServiceName(getenv("SERVICE_NAME", ""))
	if err != nil {
		return Config{}, err
	}
	cfg.Service = service

	cfg.HTTP.Port, err = getenvInt("HTTP_PORT", 8080)
	if err != nil {
		return Config{}, err
	}

	cfg.PG.DSN = strings.TrimSpace(getenv("POSTGRES_DSN", ""))
	if cfg.PG.DSN == "" {
		return Config{}, errors.New("POSTGRES_DSN is required")
	}

	cfg.Redis.Addr = strings.TrimSpace(getenv("REDIS_ADDR", ""))
	if cfg.Redis.Addr == "" {
		return Config{}, errors.New("REDIS_ADDR is required")
	}

	cfg.MinIO.Endpoint = strings.TrimSpace(getenv("MINIO_ENDPOINT", ""))
	if cfg.MinIO.Endpoint == "" {
		return Config{}, errors.New("MINIO_ENDPOINT is required")
	}
	cfg.MinIO.AccessKey = strings.TrimSpace(getenv("MINIO_ACCESS_KEY", getenv("MINIO_ROOT_USER", "")))
	if cfg.MinIO.AccessKey == "" {
		return Config{}, errors.New("MINIO_ACCESS_KEY is required (or set MINIO_ROOT_USER)")
	}
	cfg.MinIO.SecretKey = strings.TrimSpace(getenv("MINIO_SECRET_KEY", getenv("MINIO_ROOT_PASSWORD", "")))
	if cfg.MinIO.SecretKey == "" {
		return Config{}, errors.New("MINIO_SECRET_KEY is required (or set MINIO_ROOT_PASSWORD)")
	}
	cfg.MinIO.Bucket = strings.TrimSpace(getenv("MINIO_BUCKET", "vod"))
	cfg.MinIO.UseSSL = getenvBool("MINIO_USE_SSL", false)

	cfg.ShutdownTimeout, err = getenvDuration("SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func parseServiceName(v string) (ServiceName, error) {
	v = strings.TrimSpace(v)
	switch ServiceName(v) {
	case ServiceAPI, ServiceWorker:
		return ServiceName(v), nil
	case "":
		return "", errors.New("SERVICE_NAME is required (api|worker)")
	default:
		return "", fmt.Errorf("invalid SERVICE_NAME %q (expected api|worker)", v)
	}
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

func getenvInt(key string, def int) (int, error) {
	raw := strings.TrimSpace(getenv(key, ""))
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an int, got %q: %w", key, raw, err)
	}
	return n, nil
}

func getenvBool(key string, def bool) bool {
	raw := strings.TrimSpace(getenv(key, ""))
	if raw == "" {
		return def
	}
	switch strings.ToLower(raw) {
	case "1", "t", "true", "y", "yes", "on":
		return true
	case "0", "f", "false", "n", "no", "off":
		return false
	default:
		return def
	}
}

func getenvDuration(key string, def time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(getenv(key, ""))
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration (e.g. 10s), got %q: %w", key, raw, err)
	}
	return d, nil
}


