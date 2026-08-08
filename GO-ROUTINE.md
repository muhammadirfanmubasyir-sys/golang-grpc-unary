# Goroutines in `internal/server/server.go`

This document explains every goroutine spawned in `server.go`.

---

## Goroutine 1: Server Start (lines 61-64)

```go
errCh := make(chan error, 1)
go func() {
    s.logger.Info().Str("addr", lis.Addr().String()).Msg("gRPC server starting")
    errCh <- s.grpcServer.Serve(lis)
}()
```

### What it does

Runs `grpcServer.Serve(lis)` in the background. This call **blocks** — it accepts incoming gRPC connections and handles requests until the server is stopped.

### Why a goroutine?

`Serve` blocks forever (or until `Stop`/`GracefulStop` is called). If we called it directly on the main goroutine, we'd never reach the signal handling code below. The goroutine lets `Serve` run in the background while the main goroutine waits for shutdown signals.

### Why a buffered channel?

```go
errCh := make(chan error, 1)    // capacity 1
```

When `Serve` returns (on error or shutdown), it sends the result into `errCh`. A buffered channel ensures the goroutine can send and exit immediately without waiting for a reader. If the channel were unbuffered, the goroutine would block forever if no one reads from it (goroutine leak).

### Execution flow

```
Main goroutine:                      Goroutine 1:
─────────────                        ──────────
make(errCh)
go Serve(lis) ──────────────────────→ Serve(lis) starts accepting
                                      ... blocks ...
select {                                   │
  case <-quit: (SIGINT)                    │
  case err <- errCh:                       │
}                                          │
                                         Serve returns (error or nil)
                                         errCh <- err
                                      ←────┘
receive err from errCh
return err
```

---

## Goroutine 2: Graceful Shutdown (lines 82-85)

```go
stopped := make(chan struct{})
go func() {
    s.grpcServer.GracefulStop()
    close(stopped)
}()
```

### What it does

Runs `grpcServer.GracefulStop()` in the background. This call **blocks** — it waits for all in-flight RPCs to complete before stopping.

### Why a goroutine?

`GracefulStop` blocks until all requests finish (or forever if a request hangs). We need to race it against a 30-second timeout:

```go
select {
case <-ctx.Done():           // timeout expired → force stop
    s.grpcServer.Stop()
case <-stopped:              // graceful stop completed in time
    // clean exit
}
```

Without the goroutine, we couldn't use `select` to implement the timeout fallback.

### Why `close(stopped)`?

`GracefulStop()` returns nothing — it just blocks. Wrapping it in a goroutine that calls `close(stopped)` on completion lets us signal completion through a channel. `close(stopped)` unblocks any goroutine waiting on `<-stopped`.

### Execution flow

```
Main goroutine:                      Goroutine 2:
─────────────                        ──────────
make(stopped)
go GracefulStop() ──────────────────→ GracefulStop()
                                       ... waits for in-flight requests ...
select {                                    │
  case <-ctx.Done(): (30s timeout)         │
    Stop()  ← force kill                   │
  case <-stopped:                          │
    // clean exit                          │
}                                    GracefulStop() returns
                                     close(stopped)
                                   ←────┘
receive from stopped
return nil
```

---

## Timeline: Full `Run()` Method

```
time ──────────────────────────────────────────────────────────→

Main goroutine:
  net.Listen()
  ┌─ go Serve(lis) ────────────────────────────────────────┐
  │  (goroutine 1 running)                                  │
  │                                                         │
  select {                                                  │
    case <-quit:  ← SIGINT received                         │
  }                                                         │
  │                                                         │
  ┌─ go GracefulStop() ──────────────────────────────────┐  │
  │  (goroutine 2 running)                                │  │
  │                                                       │  │
  │  select {                                             │  │
  │    case <-ctx.Done():  ← 30s timeout                  │  │
  │      Stop()                                           │  │
  │    case <-stopped:  ← GracefulStop completed          │  │
  │  }                                                    │  │
  │                                                       │  │
  │                                                       │  │
  └───────────────────────────────────────────────────────┘  │
                                                             │
  return nil                                                 │
                                                             │
goroutine 1: Serve returns, sends errCh                      │
goroutine 2: (already done)                                  │
```

---

## Summary

| Goroutine | Line | Blocks on | Why goroutine? | Signal mechanism |
|-----------|------|-----------|----------------|------------------|
| Server start | 61 | `Serve(lis)` | `Serve` blocks forever, need to handle signals | `errCh` channel |
| Graceful shutdown | 82 | `GracefulStop()` | Need to race against 30s timeout | `stopped` channel via `close()` |

Both goroutines use the same pattern: **run a blocking call in a goroutine, signal completion through a channel, read from the channel in the main goroutine's `select`**.
