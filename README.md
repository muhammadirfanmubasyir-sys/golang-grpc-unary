# gRPC Unary CRUD in Go

Production-ready gRPC service implementing a Person CRUD API with MongoDB support, repository pattern, health checks, and Docker deployment.

## Features

- **MongoDB** persistence with connection pooling and retry logic
- **In-memory fallback** for local development
- **Repository pattern** for clean architecture
- **Zerolog** structured logging
- **gRPC health checks** with MongoDB connectivity
- **gRPC reflection** (optional, for debugging)
- **Docker** support with MongoDB and mongo-express UI
- **Unit & integration tests** (testcontainers)
- **Graceful shutdown** with signal handling
- **Interceptor chain** (recovery → logging → handler)

## Prerequisites

- Go 1.25+
- Docker & Docker Compose (optional)
- [protoc](https://grpc.io/docs/protoc-installation/) (only if modifying `.proto` files)
- [grpcurl](https://github.com/fullstorydev/grpcurl) (optional, for API debugging)

## Dependencies

### Core

| Library | Version | Purpose |
|---------|---------|---------|
| `google.golang.org/grpc` | v1.83.0 | gRPC framework |
| `google.golang.org/protobuf` | v1.36.11 | Protocol Buffers |
| `github.com/rs/zerolog` | v1.35.1 | Structured logging |
| `go.mongodb.org/mongo-driver/v2` | v2.8.0 | Official MongoDB Go Driver |

### Testing

| Library | Version | Purpose |
|---------|---------|---------|
| `github.com/testcontainers/testcontainers-go` | v0.44.0 | Integration tests with Docker |

### MongoDB Driver Features Used

- **Connection pooling** (MaxPoolSize: 100, MinPoolSize: 10)
- **Automatic retry** (RetryWrites, RetryReads)
- **BSON encoding/decoding**
- **Health checks** (Ping)

## Project Structure

```
├── cmd/
│   ├── server/main.go              # Server entry point
│   └── client/main.go              # Client entry point
├── internal/
│   ├── config/config.go            # Environment-based configuration
│   ├── logger/logger.go            # Zerolog setup
│   ├── repository/
│   │   ├── repository.go           # PersonRepository interface
│   │   ├── memory.go               # In-memory implementation
│   │   ├── mongodb.go              # MongoDB implementation
│   │   ├── errors.go               # Shared errors
│   │   ├── mock.go                 # Mock for unit tests
│   │   └── mongodb_test.go         # Integration tests
│   ├── server/
│   │   ├── server.go               # Server lifecycle, graceful shutdown
│   │   ├── service.go              # PersonService CRUD (uses repository)
│   │   ├── interceptors.go         # Logging + recovery interceptors
│   │   ├── health.go               # gRPC health check with MongoDB
│   │   └── service_test.go         # Unit tests with mocks
│   └── client/client.go            # Client wrapper
├── proto/                          # Protobuf definitions
├── STRUCTURAL-TYPING.md            # Interface patterns
├── HEALTH-REFLECTION.md            # Health & reflection
├── CONCURRENCY.md                  # Concurrency patterns
├── GO-ROUTINE.md                   # Goroutine usage
├── MAKE.md                         # Make commands
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── client.ps1                      # PowerShell client menu
```

## Quick Start

### Option 1: Docker (Recommended)

Start all services (server + MongoDB + mongo-express):

```bash
make docker-up
```

Access:
- gRPC Server: `localhost:8888`
- mongo-express UI: http://localhost:8081 (admin/admin)

Run client:

```bash
make run-client-docker
```

### Option 2: Local Development

Terminal 1 - Start server (in-memory):

```bash
make run-server
```

Terminal 2 - Run client:

```bash
make run-client
```

### Option 3: Local with MongoDB

Start MongoDB first, then:

```bash
set STORAGE_TYPE=mongo
set MONGODB_URI=mongodb://localhost:27017
make run-server
```

### Option 4: WSL (Windows + Docker in WSL)

If Docker runs in WSL, run client from WSL:

```bash
make run-client-wsl
```

## Configuration

All config is via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `GRPC_PORT` | `:8888` | gRPC server listen address |
| `TLS_CERT_FILE` | (empty) | TLS certificate file path |
| `TLS_KEY_FILE` | (empty) | TLS key file path |
| `LOG_LEVEL` | `info` | Log level (trace/debug/info/warn/error/fatal/panic) |
| `STORAGE_TYPE` | `memory` | Storage backend: `memory` or `mongo` |
| `MONGODB_URI` | `mongodb://localhost:27017` | MongoDB connection string |
| `MONGODB_NAME` | `persondb` | MongoDB database name |
| `ENABLE_REFLECTION` | `false` | Enable gRPC reflection for debugging |

## Architecture

### Repository Pattern

The project uses a repository pattern to abstract storage:

```
PersonRepository interface
├── MemoryRepository (in-memory map with RWMutex)
└── MongoRepository (MongoDB with connection pooling)
```

Selection via `STORAGE_TYPE` environment variable.

### Interceptors

Request flow:

```
RecoveryInterceptor → LoggingInterceptor → Handler
```

- **RecoveryInterceptor**: Catches panics, returns gRPC Internal error
- **LoggingInterceptor**: Logs method, status code, duration

### Health Checks

gRPC health endpoint at `grpc.health.v1.Health/Check`

- Checks MongoDB connectivity (when using MongoRepository)
- Returns `SERVING` or `NOT_SERVING` status

### Graceful Shutdown

1. Stop accepting new requests (`NOT_SERVING`)
2. Close MongoDB connection
3. `GracefulStop` gRPC server (30s timeout)
4. Force `Stop` if timeout exceeded

## Commands

### Make Targets

| Target | Description |
|--------|-------------|
| `make run-server` | Run local gRPC server |
| `make run-client` | Run client (local server) |
| `make run-client-docker` | Run client for Docker server (via WSL) |
| `make run-client-wsl` | Same as `run-client-docker` |
| `make docker-up` | Start Docker containers |
| `make docker-down` | Stop Docker containers |
| `make docker-logs` | View server logs |
| `make docker-build` | Build Docker image |
| `make test` | Run all tests |
| `make test-unit` | Unit tests only |
| `make test-integration` | Integration tests only |
| `make build` | Build binaries |
| `make proto` | Regenerate protobuf code |
| `make clean` | Remove build artifacts |

### PowerShell Alternative

If Make isn't installed, see [MAKE.md](MAKE.md) for direct commands.

## API Reference

PersonService provides 4 unary RPCs:

| Method | Request | Response | Description |
|--------|---------|----------|-------------|
| `Create` | `CreatePersonRequest` | `PersonProfileResponse` | Create a new person |
| `Read` | `SinglePersonRequest` | `PersonProfileResponse` | Read person by ID |
| `Update` | `UpdatePersonRequest` | `SuccessResponse` | Update person details |
| `Delete` | `SinglePersonRequest` | `SuccessResponse` | Delete person by ID |

## Testing

### Unit Tests

Fast tests using mock repository:

```bash
make test-unit
```

### Integration Tests

Tests with real MongoDB (via testcontainers):

```bash
make test-integration
```

Requires Docker, or set external MongoDB:

```bash
set TEST_MONGODB_URI=mongodb://localhost:27017
make test-integration
```

### Run All Tests

```bash
make test
```

## Docker

### Services

| Service | Port | Description |
|---------|------|-------------|
| server | 8888 | gRPC server |
| mongodb | 27017 | MongoDB database |
| mongo-express | 8081 | MongoDB web UI (admin/admin) |

### Commands

```bash
make docker-up      # Start all services
make docker-down    # Stop and remove volumes
make docker-logs    # View server logs
```

## Debugging

### gRPC Reflection

Enable via environment variable:

```bash
set ENABLE_REFLECTION=true
make run-server
```

### grpcurl Examples

List services:

```bash
grpcurl -plaintext localhost:8888 list
```

List methods:

```bash
grpcurl -plaintext localhost:8888 list personservice.PersonService
```

Create person:

```bash
grpcurl -plaintext -d '{"name":"John","email":"john@test.com","phoneNumber":"123"}' \
  localhost:8888 personservice.PersonService/Create
```

Read person:

```bash
grpcurl -plaintext -d '{"id":1}' \
  localhost:8888 personservice.PersonService/Read
```

## Documentation

- [STRUCTURAL-TYPING.md](STRUCTURAL-TYPING.md) - Repository interface pattern
- [HEALTH-REFLECTION.md](HEALTH-REFLECTION.md) - Health checks and reflection
- [CONCURRENCY.md](CONCURRENCY.md) - Concurrency patterns
- [GO-ROUTINE.md](GO-ROUTINE.md) - Goroutine usage
- [MAKE.md](MAKE.md) - Make commands and installation

## License

MIT
