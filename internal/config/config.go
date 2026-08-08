package config

import "os"

type Config struct {
	GRPCPort    string
	TLSCertFile string
	TLSKeyFile  string
	LogLevel    string
}

func Load() *Config {
	return &Config{
		GRPCPort:    getEnv("GRPC_PORT", ":8888"),
		TLSCertFile: getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:  getEnv("TLS_KEY_FILE", ""),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
