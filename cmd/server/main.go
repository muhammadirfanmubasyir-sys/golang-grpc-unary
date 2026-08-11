package main

import (
	"fmt"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/logger"
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/repository"
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/server"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)

	repo, err := initRepository(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize repository")
	}

	srv := server.New(cfg, log, repo)
	if err := srv.Run(); err != nil {
		log.Fatal().Err(err).Msg("server failed")
	}
}

func initRepository(cfg *config.Config) (repository.PersonRepository, error) {
	switch cfg.StorageType {
	case "redis":
		return initRedisRepository(cfg)
	case "memory", "":
		return repository.NewMemoryRepository(), nil
	default:
		return nil, fmt.Errorf("unknown storage type: %s", cfg.StorageType)
	}
}

func initRedisRepository(cfg *config.Config) (*repository.RedisRepository, error) {
	var repo *repository.RedisRepository
	var err error

	maxRetries := 5
	backoff := 1 * time.Second

	for attempt := 1; attempt <= maxRetries; attempt++ {
		repo, err = repository.NewRedisRepository(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
		if err == nil {
			return repo, nil
		}

		if attempt < maxRetries {
			time.Sleep(backoff)
			backoff *= 2
		}
	}

	return nil, fmt.Errorf("failed to connect to Redis after %d attempts: %w", maxRetries, err)
}
