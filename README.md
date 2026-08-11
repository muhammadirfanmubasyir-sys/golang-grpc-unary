# gRPC Unary CRUD in Go

Production-ready gRPC service with zerolog, health checks, interceptors, and Docker support.

## Prerequisites

- Go 1.25+
- Docker & Docker Compose (optional)
- [protoc](https://grpc.io/docs/protoc-installation/) (only if modifying `.proto` files)

## Project Structure

```
├── cmd/
│   ├── server/main.go          # Server entry point, repository init
│   └── client/main.go          # Client entry point
├── internal/
│   ├── config/config.go        # Environment-based configuration
│   ├── logger/logger.go        # Zerolog setup
│   ├── repository/
│   │   ├── person_repository.go      # Repository interface
│   │   ├── memory_repository.go      # In-memory implementation
│   │   ├── redis_repository.go       # Redis implementation
│   │   ├── memory_repository_test.go # Memory unit tests
│   │   └── redis_repository_test.go  # Redis integration tests
│   ├── server/
│   │   ├── server.go           # Server lifecycle, graceful shutdown
│   │   ├── service.go          # PersonService CRUD (uses repository interface)
│   │   ├── service_test.go     # Service unit tests
│   │   ├── interceptors.go     # Logging + recovery interceptors
│   │   └── health.go           # gRPC health check
│   └── client/client.go        # Client wrapper
├── proto/                      # Protobuf definitions
├── Dockerfile
├── docker-compose.yml
└── Makefile
```

## Quick Start

### Run locally

**Linux/macOS (make):**
```bash
make run-server   # start server
make run-client   # in another terminal
```

 
### Run with Docker

```bash
docker compose up --build
```

## Configuration

All config is via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `GRPC_PORT` | `:8888` | gRPC server listen address |
| `TLS_CERT_FILE` | (empty) | TLS certificate file path |
| `TLS_KEY_FILE` | (empty) | TLS key file path |
| `LOG_LEVEL` | `info` | Log level (trace/debug/info/warn/error/fatal/panic) |
| `STORAGE_TYPE` | `memory` | Storage backend: `memory` or `redis` |
| `REDIS_ADDR` | `localhost:6379` | Redis server address |
| `REDIS_PASSWORD` | (empty) | Redis password |
| `REDIS_DB` | `0` | Redis database number |

## Commands

| Command (Linux/macOS) | Command (Windows) | Description |
|------------------------|-------------------|-------------|
| `make proto` | `.\make.ps1 proto` | Regenerate protobuf code |
| `make build` | `.\make.ps1 build` | Build server and client binaries |
| `make run-server` | `.\make.ps1 run-server` | Start gRPC server |
| `make run-client` | `.\make.ps1 run-client` | Run gRPC client |
| `make test` | `.\make.ps1 test` | Run all tests |
| `make test-unit` | `.\make.ps1 test-unit` | Run unit tests only (no Docker) |
| `make test-integration` | `.\make.ps1 test-integration` | Run Redis integration tests (auto-detects local Redis or testcontainers) |
| `make docker-build` | `.\make.ps1 docker-build` | Build Docker image |
| `make docker-up` | `.\make.ps1 docker-up` | Start with Docker Compose |
| `make clean` | `.\make.ps1 clean` | Remove build artifacts |

## API

PersonService provides 4 unary RPCs:

| Method | Request | Response | Description |
|--------|---------|----------|-------------|
| `Create` | `CreatePersonRequest` | `PersonProfileResponse` | Create a new person |
| `Read` | `SinglePersonRequest` | `PersonProfileResponse` | Read person by ID |
| `Update` | `UpdatePersonRequest` | `SuccessResponse` | Update person details |
| `Delete` | `SinglePersonRequest` | `SuccessResponse` | Delete person by ID |

## Repository Architecture

The project uses a **repository pattern** with a shared interface. The storage backend is selected at startup via the `STORAGE_TYPE` environment variable.

```
PersonRepository (interface)
├── MemoryRepository   (STORAGE_TYPE=memory)
└── RedisRepository    (STORAGE_TYPE=redis)
```

### Request Flow

```
gRPC Client
    │
    ▼
grpcServer.Serve()
    │
    ▼
Interceptors (Recovery → Logging)
    │
    ▼
PersonService.Create/Read/Update/Delete
    │
    ▼
PersonRepository (interface)
    │
    ├──► MemoryRepository  (in-memory map + sync.RWMutex)
    └──► RedisRepository   (Redis server via go-redis/v9)
```

### Memory Repository Flow

Uses an in-memory `map[int32]Person` protected by `sync.RWMutex`.

| Operation | Mechanism |
|-----------|-----------|
| **Create** | `Lock` → assign `nextID` → insert into map → increment `nextID` → `Unlock` |
| **Read** | `RLock` → lookup by ID → `RUnlock` |
| **Update** | `Lock` → lookup by ID → update fields → `Unlock` |
| **Delete** | `Lock` → check existence → delete from map → `Unlock` |

- Reads use `RLock` (shared, concurrent reads allowed)
- Writes use `Lock` (exclusive, one write at a time)
- Auto-incrementing ID counter (`nextID`)

### Redis Repository Flow

Uses Redis hashes for storage. Each person is stored as a Redis hash at key `person:{id}`.

| Operation | Redis Commands | Key Pattern |
|-----------|---------------|-------------|
| **Create** | `INCR person:next_id` → `HSET person:{id}` | `person:next_id` (sequence), `person:{id}` (hash) |
| **Read** | `HGETALL person:{id}` | `person:{id}` |
| **Update** | `EXISTS person:{id}` → `HSET person:{id}` | `person:{id}` |
| **Delete** | `DEL person:{id}` | `person:{id}` |

- All operations use `context.WithTimeout` (5s default)
- Connection pooling: `PoolSize=10*NumCPU`, `MinIdleConns=2`
- Retry/backoff on server startup: 5 attempts, exponential backoff (1s→2s→4s→8s→16s)

### Redis Key Schema

```
person:next_id          → string (auto-increment counter)
person:{id}             → hash
  ├── name              → string
  ├── email             → string
  └── phone_number      → string
```

### Redis API Commands Used

| Command | Usage | Description |
|---------|-------|-------------|
| `PING` | Health check on connection | Verify Redis is reachable |
| `INCR` | Generate next person ID | Atomic increment on `person:next_id` |
| `HSET` | Create/update person | Set multiple hash fields |
| `HGETALL` | Read person | Get all fields of a hash |
| `EXISTS` | Check person exists | Verify key exists before update |
| `DEL` | Delete person | Remove hash key |
| `CLOSE` | Shutdown | Release connection pool |

### Unit Tests

```bash
# Memory repository tests
go test ./internal/repository/ -v -run "Memory"

# Service tests (uses memory repository)
go test ./internal/server/ -v
```

### Integration Tests (requires Docker)

```bash
# Redis integration tests (uses testcontainers)
go test ./internal/repository/ -v -run "Redis"
```

## Regenerating Proto

```bash
make proto
```

## License

MIT
