package server

import (
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func NewHealthServer() *health.Server {
	h := health.NewServer()
	h.SetServingStatus("personservice.PersonService", healthpb.HealthCheckResponse_SERVING)
	return h
}
