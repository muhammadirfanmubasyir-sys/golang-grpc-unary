package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/repository"
)

func setupMongo(t *testing.T) (string, func()) {
	t.Helper()

	if uri := os.Getenv("TEST_MONGODB_URI"); uri != "" {
		t.Logf("using external MongoDB: %s", uri)
		return uri, func() {}
	}

	t.Log("TEST_MONGODB_URI not set, attempting to start container...")
	return setupMongoContainer(t)
}

func setupMongoContainer(t *testing.T) (string, func()) {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "mongo:7",
		ExposedPorts: []string{"27017/tcp"},
		WaitingFor:   wait.ForListeningPort("27017/tcp").WithStartupTimeout(60 * time.Second),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Skipf("skipping integration tests: failed to start container (is Docker running?): %v", err)
	}

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get host: %v", err)
	}

	port, err := container.MappedPort(ctx, "27017")
	if err != nil {
		t.Fatalf("failed to get mapped port: %v", err)
	}

	uri := "mongodb://" + host + ":" + port.Port()

	cleanup := func() {
		_ = container.Terminate(ctx)
	}

	return uri, cleanup
}

func TestMongoRepository_Create(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	person, err := repo.Create(ctx, "John", "john@test.com", "123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if person.ID != 1 {
		t.Errorf("expected id 1, got %d", person.ID)
	}
	if person.Name != "John" {
		t.Errorf("expected name John, got %s", person.Name)
	}
	if person.Email != "john@test.com" {
		t.Errorf("expected email john@test.com, got %s", person.Email)
	}
	if person.PhoneNumber != "123" {
		t.Errorf("expected phone 123, got %s", person.PhoneNumber)
	}
}

func TestMongoRepository_GetByID(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	created, err := repo.Create(ctx, "Jane", "jane@test.com", "456")
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}

	found, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found.Name != "Jane" {
		t.Errorf("expected name Jane, got %s", found.Name)
	}
	if found.Email != "jane@test.com" {
		t.Errorf("expected email jane@test.com, got %s", found.Email)
	}
}

func TestMongoRepository_GetByID_NotFound(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	_, err = repo.GetByID(ctx, 999)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMongoRepository_Update(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	created, err := repo.Create(ctx, "Old", "old@test.com", "111")
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}

	err = repo.Update(ctx, created.ID, "New", "new@test.com", "222")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	updated, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.Name != "New" {
		t.Errorf("expected name New, got %s", updated.Name)
	}
	if updated.Email != "new@test.com" {
		t.Errorf("expected email new@test.com, got %s", updated.Email)
	}
	if updated.PhoneNumber != "222" {
		t.Errorf("expected phone 222, got %s", updated.PhoneNumber)
	}
}

func TestMongoRepository_Update_NotFound(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	err = repo.Update(ctx, 999, "X", "x@x.com", "000")
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMongoRepository_Delete(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	created, err := repo.Create(ctx, "Del", "del@test.com", "333")
	if err != nil {
		t.Fatalf("failed to create person: %v", err)
	}

	err = repo.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = repo.GetByID(ctx, created.ID)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMongoRepository_Delete_NotFound(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	err = repo.Delete(ctx, 999)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMongoRepository_CRUD_FullCycle(t *testing.T) {
	uri, cleanup := setupMongo(t)
	defer cleanup()

	logger := zerolog.Nop()
	repo, err := repository.NewMongoRepository(context.Background(), logger, uri, "testdb")
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}
	defer repo.Close()

	ctx := context.Background()

	p1, err := repo.Create(ctx, "Alice", "alice@test.com", "111")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	p2, err := repo.Create(ctx, "Bob", "bob@test.com", "222")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if p1.ID == p2.ID {
		t.Error("expected different IDs for different persons")
	}

	found, err := repo.GetByID(ctx, p1.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if found.Name != "Alice" {
		t.Errorf("expected name Alice, got %s", found.Name)
	}

	err = repo.Update(ctx, p1.ID, "Alice Updated", "alice_new@test.com", "333")
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	updated, err := repo.GetByID(ctx, p1.ID)
	if err != nil {
		t.Fatalf("get after update failed: %v", err)
	}
	if updated.Name != "Alice Updated" {
		t.Errorf("expected name Alice Updated, got %s", updated.Name)
	}

	err = repo.Delete(ctx, p2.ID)
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = repo.GetByID(ctx, p2.ID)
	if err != repository.ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}

	err = repo.Ping(ctx)
	if err != nil {
		t.Errorf("ping failed: %v", err)
	}
}
