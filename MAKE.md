# Make Commands

## Available Targets

| Target | Description |
|--------|-------------|
| `make run-server` | Run local gRPC server |
| `make run-client` | Run client (connects to local server) |
| `make run-client-docker` | Run client for Docker server (via WSL) |
| `make run-client-wsl` | Same as `run-client-docker` |
| `make docker-up` | Start Docker containers (server + MongoDB + mongo-express) |
| `make docker-down` | Stop Docker containers and remove volumes |
| `make docker-logs` | View server logs in real-time |
| `make docker-build` | Build Docker image |
| `make test` | Run all tests |
| `make test-unit` | Run unit tests only |
| `make test-integration` | Run integration tests only |
| `make build` | Build server and client binaries |
| `make proto` | Regenerate protobuf/gRPC code |
| `make clean` | Remove build artifacts |

## Usage Examples

### Local Development
```bash
# Terminal 1: Start server
make run-server

# Terminal 2: Run client
make run-client
```

### Docker Development
```bash
# Start all services
make docker-up

# Run client (from WSL)
make run-client-docker

# View logs
make docker-logs

# Stop services
make docker-down
```

### Testing
```bash
# Run all tests
make test

# Unit tests only (fast, no Docker needed)
make test-unit

# Integration tests (needs Docker or external MongoDB)
make test-integration
```

---

# How to Install Make on Windows

## Manual Installation (GnuWin32)

If you prefer downloading an installer manually or are working on an older version of Windows, use the GnuWin32 project.

1. Go to the GnuWin32 Make Page(https://gnuwin32.sourceforge.net/packages/make.htm) and download the Setup program.
2. Run the installer and proceed through the steps. Copy the installation path (usually C:\Program Files (x86)\GnuWin32\bin).
3. Open the Windows Start Menu, search for "Environment Variables", and select Edit the system environment variables.
4. Click Environment Variables, find the Path variable under System variables, and click Edit.
5. Click New and paste the copied installation path.
6. Click OK to save and exit.

## Alternative: Using PowerShell

If you don't have Make installed, you can run commands directly:

```powershell
# Run server
go run ./cmd/server

# Run client
go run ./cmd/client

# Run client for Docker (WSL)
wsl bash -c "cd /mnt/d/PROJECTS/golang/projects/golang-grpc-unary && GRPC_CLIENT_ADDR=localhost:8888 go run ./cmd/client"

# Docker commands
docker compose up --build -d
docker compose down -v
docker compose logs -f server

# Tests
go test -v ./...
go test -v ./internal/server/...
```
