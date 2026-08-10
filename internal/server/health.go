package server

import (
	"context"
	"time"

	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/repository"
)

type HealthServer struct {
	*health.Server
	repo repository.PersonRepository
}

func NewHealthServer(repo repository.PersonRepository) *HealthServer {
	h := health.NewServer()
	return &HealthServer{
		Server: h,
		repo:   repo,
	}
}

func (h *HealthServer) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if req.GetService() == "personservice.PersonService" {
		checkCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()

		if err := h.repo.Ping(checkCtx); err != nil {
			h.SetServingStatus("personservice.PersonService", healthpb.HealthCheckResponse_NOT_SERVING)
			return &healthpb.HealthCheckResponse{
				Status: healthpb.HealthCheckResponse_NOT_SERVING,
			}, nil
		}

		h.SetServingStatus("personservice.PersonService", healthpb.HealthCheckResponse_SERVING)
		return &healthpb.HealthCheckResponse{
			Status: healthpb.HealthCheckResponse_SERVING,
		}, nil
	}

	return h.Server.Check(ctx, req)
}
