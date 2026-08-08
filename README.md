# gRPC Unary CRUD in Go

Production-ready gRPC service with zerolog, health checks, interceptors, and Docker support.

## Prerequisites

- Go 1.25+
- Docker & Docker Compose (optional)
- [protoc](https://grpc.io/docs/protoc-installation/) (only if modifying `.proto` files)

## Project Structure

```
├── cmd/
│   ├── server/main.go          # Server entry point
│   └── client/main.go          # Client entry point
├── internal/
│   ├── config/config.go        # Environment-based configuration
│   ├── logger/logger.go        # Zerolog setup
│   ├── server/
│   │   ├── server.go           # Server lifecycle, graceful shutdown
│   │   ├── service.go          # PersonService CRUD implementation
│   │   ├── interceptors.go     # Logging + recovery interceptors
│   │   └── health.go           # gRPC health check
│   └── client/client.go        # Client wrapper
├── proto/                      # Protobuf definitions
├── tests/                      # Unit tests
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

## Commands

| Command (Linux/macOS) | Command (Windows) | Description |
|------------------------|-------------------|-------------|
| `make proto` | `.\make.ps1 proto` | Regenerate protobuf code |
| `make build` | `.\make.ps1 build` | Build server and client binaries |
| `make run-server` | `.\make.ps1 run-server` | Start gRPC server |
| `make run-client` | `.\make.ps1 run-client` | Run gRPC client |
| `make test` | `.\make.ps1 test` | Run tests |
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

## Regenerating Proto

```bash
make proto
```

## License

MIT
