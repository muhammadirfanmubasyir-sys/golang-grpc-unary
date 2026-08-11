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
	"google.golang.org/grpc/health"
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
	healthSrv  *health.Server
	repo       repository.PersonRepository
}

func New(cfg *config.Config, logger zerolog.Logger, repo repository.PersonRepository) *Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			RecoveryInterceptor(logger),
			LoggingInterceptor(logger),
		),
	)

	personSvc := NewPersonService(logger, repo)
	pb.RegisterPersonServiceServer(grpcServer, personSvc)

	healthSrv := NewHealthServer()
	healthpb.RegisterHealthServer(grpcServer, healthSrv)

	reflection.Register(grpcServer)

	return &Server{
		grpcServer: grpcServer,
		logger:     logger,
		cfg:        cfg,
		healthSrv:  healthSrv,
		repo:       repo,
	}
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

	if err := s.repo.Close(); err != nil {
		s.logger.Error().Err(err).Msg("failed to close repository")
	}

	return nil
}
