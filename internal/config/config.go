package config

import "os"

type Config struct {
	GRPCPort         string
	TLSCertFile      string
	TLSKeyFile       string
	LogLevel         string
	StorageType      string
	MongoDBURI       string
	MongoDBName      string
	EnableReflection bool
}

func Load() *Config {
	return &Config{
		GRPCPort:         getEnv("GRPC_PORT", ":8888"),
		TLSCertFile:      getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:       getEnv("TLS_KEY_FILE", ""),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		StorageType:      getEnv("STORAGE_TYPE", "memory"),
		MongoDBURI:       getEnv("MONGODB_URI", "mongodb://localhost:27017"),
		MongoDBName:      getEnv("MONGODB_NAME", "persondb"),
		EnableReflection: getEnv("ENABLE_REFLECTION", "false") == "true",
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
