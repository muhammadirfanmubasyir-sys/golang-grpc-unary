# Concurrency Patterns in This Project

This document explains every concurrency pattern used across the codebase.

---

## 1. Read-Write Mutex (`sync.RWMutex`) — `internal/server/service.go`

The `PersonService` uses an in-memory `map[int32]person` as its data store. Since gRPC handles each request in its own goroutine, multiple requests can access the map concurrently. Go maps are **not safe for concurrent use**, so a mutex is required.

### The struct

```go
type PersonService struct {
    store  map[int32]person
    mu     sync.RWMutex   // guards store and nextID
    nextID int32
}
```

### Pattern: Read-Only Operations Use `RLock`

`Read` only needs to look up a value — it doesn't modify the map. Multiple goroutines can read simultaneously without blocking each other:

```go
func (s *PersonService) Read(...) {
    s.mu.RLock()          // acquires read lock (multiple readers allowed)
    p, ok := s.store[id]
    s.mu.RUnlock()        // releases read lock
    ...
}
```

**Why `RLock` instead of `Lock`?** `RLock` allows multiple concurrent readers. If we used `Lock` here, a Read call would block all other Reads and Writes, even though reading doesn't mutate state. This is the classic **reader-writer lock** pattern — maximize read throughput.

### Pattern: Write Operations Use `Lock`

`Create`, `Update`, and `Delete` mutate the map, so they need an exclusive lock:

```go
func (s *PersonService) Create(...) {
    s.mu.Lock()           // acquires exclusive lock (blocks all other readers AND writers)
    s.store[id] = person
    s.nextID++
    s.mu.Unlock()         // releases lock
    ...
}
```

### Pattern: Early Unlock on Error Path

`Update` and `Delete` check a condition while holding the lock, then unlock early before returning on the error path:

```go
func (s *PersonService) Update(...) {
    s.mu.Lock()
    p, ok := s.store[id]
    if !ok {
        s.mu.Unlock()                    // unlock BEFORE returning
        return nil, status.Errorf(codes.NotFound, ...)
    }
    // modify and write back
    s.store[p.ID] = p
    s.mu.Unlock()
    ...
}
```

**Why unlock early?** The lock must be released on every code path. If we forget to unlock before returning on the error path, the mutex is permanently locked and the server deadlocks. The pattern is:

```
lock → check → [if error: unlock + return] → mutate → unlock → return
```

### Pattern: Operations Outside the Lock

Logging and response construction happen **after** the unlock. This keeps the critical section (the code that actually needs the lock) as small as possible:

```go
s.mu.Lock()
s.store[id] = person
s.mu.Unlock()

// below here: no lock held, safe to log without blocking other goroutines
s.logger.Info().Int32("id", p.ID).Msg("person created")
```

---

## 2. Buffered Channel for Server Errors — `internal/server/server.go`

```go
errCh := make(chan error, 1)     // buffered channel with capacity 1
go func() {
    errCh <- s.grpcServer.Serve(lis)   // sends error into channel
}()
```

**Why buffered?** `Serve` blocks until the server stops. If the channel were unbuffered (`make(chan error)`), the goroutine would block on `errCh <-` until something reads from the channel. A buffered channel with capacity 1 lets the goroutine send the value and exit immediately, without waiting for a reader. This avoids a goroutine leak if the signal channel (`quit`) wins the `select` race.

---

## 3. Signal Channel for Graceful Shutdown — `internal/server/server.go`

```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
```

**What happens:** The OS sends `SIGINT` (Ctrl+C) or `SIGTERM` (Docker stop) to the process. `signal.Notify` delivers these to the `quit` channel. The `select` below waits for either a shutdown signal or a server error:

```go
select {
case <-quit:           // signal received
    ...
case err := <-errCh:   // server error
    return err
}
```

**Why buffered?** `signal.Notify` sends non-blocking — if the channel is full, the signal is dropped. A capacity of 1 ensures the signal is received even if nothing is reading the channel at that exact moment.

---

## 4. Graceful Shutdown with Timeout — `internal/server/server.go`

```go
stopped := make(chan struct{})
go func() {
    s.grpcServer.GracefulStop()   // waits for in-flight requests to finish
    close(stopped)                // signals completion
}()

select {
case <-ctx.Done():           // 30s timeout expired
    s.grpcServer.Stop()      // force-kill: drop all connections
case <-stopped:              // graceful shutdown completed in time
    // clean exit
}
```

**Two-phase shutdown:**

1. **`GracefulStop()`** — stops accepting new connections and waits for all in-flight RPCs to complete. This is the "polite" shutdown.
2. **`Stop()`** — immediately closes all connections. This is the "forced" shutdown.

The `select` races the graceful shutdown against a 30-second timeout. If in-flight requests don't finish in time, `Stop()` is called to prevent the server from hanging indefinitely.

**Why `close(stopped)`?** `GracefulStop()` doesn't return a value — it just blocks. Wrapping it in a goroutine that closes `stopped` on completion lets us use `select` to race it against `ctx.Done()`.

---

## 5. Panic Recovery in Interceptors — `internal/server/interceptors.go`

```go
func RecoveryInterceptor(logger zerolog.Logger) grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
        defer func() {
            if r := recover(); r != nil {
                // log the panic with stack trace
                err = status.Errorf(codes.Internal, "internal server error")
            }
        }()
        return handler(ctx, req)
    }
}
```

**Why this matters for concurrency:** Each gRPC request runs in its own goroutine. A panic in one goroutine kills only that goroutine (not the whole process), but without recovery, the gRPC framework would see a disconnection. `recover()` catches the panic and converts it to a proper gRPC error response, keeping the server alive for other requests.

The `defer` runs when the handler's goroutine stack unwinds due to `panic()`. The named return values (`resp`, `err`) let the deferred function modify what the interceptor returns.

---

## 6. Interceptor Chain Execution — `internal/server/server.go`

```go
grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        RecoveryInterceptor(logger),      // runs first (outermost)
        LoggingInterceptor(logger),       // runs second (innermost)
    ),
)
```

**Execution order for a request:**

```
Request arrives
    → RecoveryInterceptor.entry
        → LoggingInterceptor.entry
            → handler (the actual service method)
        ← LoggingInterceptor.exit (logs duration)
    ← RecoveryInterceptor.exit (catches panics)
Response returned
```

Each interceptor wraps the next, forming a chain. The **first** interceptor listed is the **outermost** layer. `RecoveryInterceptor` is first so it can catch panics from `LoggingInterceptor` or the handler itself.

---

## Why LoggingInterceptor When We Already Have `logger.go`?

They serve different purposes:

| File | What it does |
|------|-------------|
| `internal/logger/logger.go` | **Initializes** the zerolog logger (output format, log level). It creates the logger instance — a one-time setup concern. |
| `LoggingInterceptor` in `interceptors.go` | **Uses** the logger to automatically log every incoming gRPC request. It's middleware that runs on every request without the handler needing to call `logger.Info()` itself. |

### What LoggingInterceptor Does

Every gRPC call (Create, Read, Update, Delete) automatically goes through this interceptor. It logs:

- **`method`** — which RPC was called (e.g., `/personservice.PersonService/Create`)
- **`code`** — the gRPC status code (`OK`, `NotFound`, `InvalidArgument`, etc.)
- **`duration`** — how long the request took

```go
// This runs automatically for every request — no code needed in service.go
{"level":"info","method":"/personservice.PersonService/Create","code":"OK","duration":"1.2ms","message":"gRPC request"}
```

### Why Both?

- **`service.go`** logs **business-level events** — "person created", "person deleted" — with domain-specific fields (id, name, email). This is application logic.
- **`LoggingInterceptor`** logs **infrastructure-level events** — every request with method, status, and latency. This is cross-cutting concern that applies to ALL handlers uniformly.

Without the interceptor, you'd have to add the same logging boilerplate to every single handler. The interceptor centralizes it.

---

## Why RecoveryInterceptor?

### The Problem

Each gRPC request is handled in its **own goroutine**. If a handler panics:

1. That goroutine's stack unwinds and dies
2. The client gets a disconnection (not a proper error response)
3. The server **stays running** (Go doesn't crash on goroutine panics)
4. But the request is silently lost with no error logged

### What RecoveryInterceptor Does

```go
defer func() {
    if r := recover(); r != nil {
        // log the panic with stack trace
        err = status.Errorf(codes.Internal, "internal server error")
    }
}()
return handler(ctx, req)
```

It wraps every handler with `recover()`. If a panic happens:

1. **Catches** the panic before the goroutine dies
2. **Logs** the panic value + full stack trace (critical for debugging)
3. **Returns** a proper gRPC `Internal` error to the client
4. **Server keeps running** — other requests are unaffected

### Without RecoveryInterceptor

```
Client sends Create → handler panics → goroutine dies → client gets disconnect
                                        (no log, no error response)
```

### With RecoveryInterceptor

```
Client sends Create → handler panics → recover catches it
    → logs: {"level":"error","method":"...Create","panic":"nil pointer","stack":"..."}
    → returns: codes.Internal "internal server error"
    → server continues handling other requests
```

---

## Summary Table

| Pattern | Where | Why |
|---------|-------|-----|
| `sync.RWMutex` (RLock) | `Read` | Multiple readers can proceed simultaneously |
| `sync.RWMutex` (Lock) | `Create`, `Update`, `Delete` | Exclusive access for writes |
| Early unlock on error | `Update`, `Delete` | Prevents deadlock on early returns |
| Work outside critical section | All CRUD methods | Minimizes lock contention |
| Buffered error channel | `Server.Run` | Prevents goroutine leak on `Serve` |
| Signal channel | `Server.Run` | Graceful shutdown on SIGINT/SIGTERM |
| Two-phase shutdown with timeout | `Server.Run` | Graceful → forced fallback after 30s |
| `recover()` in deferred func | `RecoveryInterceptor` | Prevents panics from crashing the server |
| Interceptor chain | `Server.New` | Layered cross-cutting concerns (logging, recovery) |
