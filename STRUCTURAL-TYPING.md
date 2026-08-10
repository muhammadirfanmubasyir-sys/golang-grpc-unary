# Structural Typing in Go

This project demonstrates Go's structural typing system through the `PersonRepository` interface and its implementations.

---

## The Interface Contract

```go
// internal/repository/repository.go
type PersonRepository interface {
    Create(ctx context.Context, name, email, phone string) (*Person, error)
    GetByID(ctx context.Context, id int32) (*Person, error)
    Update(ctx context.Context, id int32, name, email, phone string) error
    Delete(ctx context.Context, id int32) error
    Ping(ctx context.Context) error
    Close() error
}
```

---

## Implementations

### MemoryRepository (`memory.go`)

| Method | Implementation |
|--------|----------------|
| `Create` | Adds to `map[int32]*Person`, increments `nextID` |
| `GetByID` | Reads from map, returns `ErrNotFound` if missing |
| `Update` | Finds in map, overwrites fields |
| `Delete` | `delete(map, key)` |
| `Ping` | Returns `nil` (always healthy) |
| `Close` | Returns `nil` (nothing to close) |

**Concurrency**: Protected by `sync.RWMutex`
- Reads (`GetByID`): `RLock`
- Writes (`Create`, `Update`, `Delete`): `Lock`

### MongoRepository (`mongodb.go`)

| Method | Implementation |
|--------|----------------|
| `Create` | `getNextID()` + `collection.InsertOne()` |
| `GetByID` | `collection.FindOne()` with `bson.M{"id": id}` |
| `Update` | `collection.UpdateOne()` with `$set` operator |
| `Delete` | `collection.DeleteOne()` |
| `Ping` | `client.Ping()` to MongoDB server |
| `Close` | `client.Disconnect()` with 5s timeout |

**Concurrency**: MongoDB handles it internally (ACID operations)

---

## Key Differences

```
Memory                           MongoDB
─────────────────────────────────────────────────────
map[int32]*Person                persons collection
sync.RWMutex                     MongoDB transactions
nextID++                         counters collection (atomic)
Returns ErrNotFound              Returns mongo.ErrNoDocuments → ErrNotFound
Ping/Close are no-ops            Ping/Close talk to MongoDB server
Data lost on restart             Data persists on disk
```

---

## How Go Knows It Implements the Interface

Go uses **structural typing** - if a struct has all methods with matching signatures, it automatically satisfies the interface. No `implements` keyword needed.

```go
// This compiles because MongoRepository has all 6 methods
var repo PersonRepository = &MongoRepository{}

// This also compiles
var repo PersonRepository = &MemoryRepository{}
```

---

## Selection Logic (`server.go`)

```go
switch cfg.StorageType {
case "mongo":
    repo, err = repository.NewMongoRepositoryWithRetry(ctx, logger, cfg.MongoDBURI, cfg.MongoDBName, 5)
default:
    repo = repository.NewMemoryRepository(logger)
}
```

| `STORAGE_TYPE` env var | Repository Created |
|------------------------|-------------------|
| `"mongo"` | `MongoRepository` (with 5 retry attempts) |
| Anything else / empty | `MemoryRepository` |

---

## Why This Pattern?

1. **Separation of Concerns** - Service logic is decoupled from storage implementation
2. **Testability** - Use mock repository for unit tests
3. **Flexibility** - Switch storage backends without changing business logic
4. **Interface Segregation** - Small, focused interface (6 methods)
