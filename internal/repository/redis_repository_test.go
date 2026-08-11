package repository

import (
	"context"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupRedis(t *testing.T) (string, func()) {
	t.Helper()

	if addr := os.Getenv("REDIS_TEST_ADDR"); addr != "" {
		return addr, func() {}
	}

	repo, err := NewRedisRepository("localhost:6379", "", 0)
	if err == nil {
		repo.Close()
		return "localhost:6379", func() {}
	}

	return setupRedisContainer(t)
}

func setupRedisContainer(t *testing.T) (string, func()) {
	t.Helper()

	ctx := context.Background()

	redisContainer, err := redis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").WithStartupTimeout(30),
		),
	)
	if err != nil {
		t.Skipf("skipping Redis integration test: Docker not available: %v", err)
	}

	connStr, err := redisContainer.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("failed to get connection string: %v", err)
	}

	cleanup := func() {
		if err := redisContainer.Terminate(ctx); err != nil {
			t.Errorf("failed to terminate redis container: %v", err)
		}
	}

	return connStr, cleanup
}

func TestRedisRepository_Create(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()
	repo.client.FlushDB(ctx)

	p, err := repo.Create(ctx, "John", "john@test.com", "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID != 1 {
		t.Errorf("expected id 1, got %d", p.ID)
	}
	if p.Name != "John" {
		t.Errorf("expected name John, got %s", p.Name)
	}
}

func TestRedisRepository_Create_AutoIncrement(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()
	repo.client.FlushDB(ctx)

	p1, _ := repo.Create(ctx, "A", "a@test.com", "1")
	p2, _ := repo.Create(ctx, "B", "b@test.com", "2")

	if p2.ID != p1.ID+1 {
		t.Errorf("expected id %d, got %d", p1.ID+1, p2.ID)
	}
}

func TestRedisRepository_GetByID(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()
	repo.client.FlushDB(ctx)

	created, _ := repo.Create(ctx, "Jane", "jane@test.com", "456")

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "Jane" {
		t.Errorf("expected name Jane, got %s", got.Name)
	}
	if got.Email != "jane@test.com" {
		t.Errorf("expected email jane@test.com, got %s", got.Email)
	}
	if got.PhoneNumber != "456" {
		t.Errorf("expected phone 456, got %s", got.PhoneNumber)
	}
}

func TestRedisRepository_GetByID_NotFound(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	_, err = repo.GetByID(ctx, 999)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestRedisRepository_Update(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()
	repo.client.FlushDB(ctx)

	created, _ := repo.Create(ctx, "Old", "old@test.com", "111")

	updated, err := repo.Update(ctx, created.ID, "New", "new@test.com", "222")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Name != "New" {
		t.Errorf("expected name New, got %s", updated.Name)
	}

	got, _ := repo.GetByID(ctx, created.ID)
	if got.Name != "New" {
		t.Errorf("expected updated name New, got %s", got.Name)
	}
}

func TestRedisRepository_Update_NotFound(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	_, err = repo.Update(ctx, 999, "X", "x@x.com", "000")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestRedisRepository_Delete(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()
	repo.client.FlushDB(ctx)

	created, _ := repo.Create(ctx, "Del", "del@test.com", "333")

	err = repo.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = repo.GetByID(ctx, created.ID)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestRedisRepository_Delete_NotFound(t *testing.T) {
	connStr, cleanup := setupRedis(t)
	defer cleanup()

	repo, err := NewRedisRepository(connStr, "", 0)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	err = repo.Delete(ctx, 999)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}
