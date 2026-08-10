package main

import (
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/logger"
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/server"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel)

	srv, err := server.New(cfg, log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create server")
	}
	if err := srv.Run(); err != nil {
		log.Fatal().Err(err).Msg("server failed")
	}
}
