# Health Checks & gRPC Reflection

This project includes gRPC health checks and optional reflection for debugging.

---

## Health Check

### What It Does

The health server monitors service availability and reports status:

- **SERVING** - Service is ready to handle requests
- **NOT_SERVING** - Service is shutting down or unhealthy

### Implementation

```go
// internal/server/health.go
type HealthServer struct {
    *health.Server
    repo repository.PersonRepository
}

func (h *HealthServer) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
    if req.GetService() == "personservice.PersonService" {
        // Ping MongoDB to verify connectivity
        if err := h.repo.Ping(checkCtx); err != nil {
            return &healthpb.HealthCheckResponse{
                Status: healthpb.HealthCheckResponse_NOT_SERVING,
            }, nil
        }
        return &healthpb.HealthCheckResponse{
            Status: healthpb.HealthCheckResponse_SERVING,
        }, nil
    }
    // ...
}
```

### Lifecycle

```
Server Start → SERVING
       ↓
Shutdown Signal → NOT_SERVING
       ↓
Close MongoDB → Graceful Stop
```

### Usage

```bash
# Check health using grpcurl
grpcurl -plaintext localhost:8888 grpc.health.v1.Health/Check

# Check specific service
grpcurl -plaintext -d '{"service": "personservice.PersonService"}' \
  localhost:8888 grpc.health.v1.Health/Check
```

### Response

```json
{
  "status": "SERVING"
}
```

---

## gRPC Reflection

### What It Does

Reflection allows tools to dynamically discover your gRPC services without `.proto` files.

### Configuration

Enable via environment variable:

```bash
# Enable reflection (for debugging)
ENABLE_REFLECTION=true

# Disable reflection (default, production)
ENABLE_REFLECTION=false
```

### Implementation

```go
// internal/server/server.go
if cfg.EnableReflection {
    reflection.Register(grpcServer)
    logger.Info().Msg("gRPC reflection enabled")
}
```

### Usage with grpcurl

```bash
# List all services
grpcurl -plaintext localhost:8888 list

# List methods in a service
grpcurl -plaintext localhost:8888 list personservice.PersonService

# Call a method (without proto file)
grpcurl -plaintext -d '{"name": "John", "email": "john@test.com", "phoneNumber": "123"}' \
  localhost:8888 personservice.PersonService/Create
```

### Security

**Disable in production** - reflection exposes your API structure.

Options for production:

1. **Environment variable** (current implementation)
   ```bash
   ENABLE_REFLECTION=false
   ```

2. **Build tags**
   ```go
   //go:build !production
   
   reflection.Register(grpcServer)
   ```

3. **Network restriction** - Only allow reflection on internal networks

---

## Summary

| Feature | Port | Default | Production |
|---------|------|---------|------------|
| Health Check | Same as gRPC (`:8888`) | Enabled | Enabled |
| Reflection | Same as gRPC (`:8888`) | Disabled | Disabled |

### Environment Variables

```bash
# Health check is always enabled (part of gRPC server)

# Reflection control
ENABLE_REFLECTION=false  # Set to "true" for debugging
```
