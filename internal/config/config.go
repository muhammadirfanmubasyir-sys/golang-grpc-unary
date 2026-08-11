package config

import (
	"os"
	"strconv"
)

type Config struct {
	GRPCPort     string
	TLSCertFile  string
	TLSKeyFile   string
	LogLevel     string
	StorageType  string
	RedisAddr    string
	RedisPassword string
	RedisDB      int
}

func Load() *Config {
	return &Config{
		GRPCPort:      getEnv("GRPC_PORT", ":8888"),
		TLSCertFile:   getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:    getEnv("TLS_KEY_FILE", ""),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
		StorageType:   getEnv("STORAGE_TYPE", "memory"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
