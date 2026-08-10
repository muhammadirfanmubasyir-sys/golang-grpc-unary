package server

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/config"
	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/repository"
	pb "github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/proto"
)

type Server struct {
	grpcServer *grpc.Server
	logger     zerolog.Logger
	cfg        *config.Config
	repo       repository.PersonRepository
	healthSrv  *HealthServer
}

func New(cfg *config.Config, logger zerolog.Logger) (*Server, error) {
	ctx := context.Background()

	var repo repository.PersonRepository
	var err error

	switch cfg.StorageType {
	case "mongo":
		logger.Info().Str("uri", cfg.MongoDBURI).Str("db", cfg.MongoDBName).Msg("initializing mongodb repository")
		repo, err = repository.NewMongoRepositoryWithRetry(ctx, logger, cfg.MongoDBURI, cfg.MongoDBName, 5)
		if err != nil {
			return nil, err
		}
	default:
		logger.Info().Msg("initializing in-memory repository")
		repo = repository.NewMemoryRepository(logger)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			RecoveryInterceptor(logger),
			LoggingInterceptor(logger),
		),
	)

	personSvc := NewPersonService(logger, repo)
	pb.RegisterPersonServiceServer(grpcServer, personSvc)

	healthSrv := NewHealthServer(repo)
	healthpb.RegisterHealthServer(grpcServer, healthSrv)

	if cfg.EnableReflection {
		reflection.Register(grpcServer)
		logger.Info().Msg("gRPC reflection enabled")
	}

	return &Server{
		grpcServer: grpcServer,
		logger:     logger,
		cfg:        cfg,
		repo:       repo,
		healthSrv:  healthSrv,
	}, nil
}

func (s *Server) Run() error {
	lis, err := net.Listen("tcp", s.cfg.GRPCPort)
	if err != nil {
		return err
	}

	s.healthSrv.SetServingStatus("personservice.PersonService", healthpb.HealthCheckResponse_SERVING)

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info().Str("addr", lis.Addr().String()).Msg("gRPC server starting")
		errCh <- s.grpcServer.Serve(lis)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		s.logger.Info().Msg("shutting down gRPC server...")
	case err := <-errCh:
		return err
	}

	s.healthSrv.SetServingStatus("personservice.PersonService", healthpb.HealthCheckResponse_NOT_SERVING)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	s.logger.Info().Msg("closing repository connection...")
	if err := s.repo.Close(); err != nil {
		s.logger.Error().Err(err).Msg("error closing repository")
	}

	stopped := make(chan struct{})
	go func() {
		s.grpcServer.GracefulStop()
		close(stopped)
	}()

	select {
	case <-ctx.Done():
		s.logger.Warn().Msg("shutdown timed out, forcing stop")
		s.grpcServer.Stop()
	case <-stopped:
		s.logger.Info().Msg("gRPC server stopped gracefully")
	}

	return nil
}
