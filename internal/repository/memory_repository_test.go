package repository

import (
	"context"
	"testing"
)

func TestMemoryRepository_Create(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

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
	if p.Email != "john@test.com" {
		t.Errorf("expected email john@test.com, got %s", p.Email)
	}
	if p.PhoneNumber != "123" {
		t.Errorf("expected phone 123, got %s", p.PhoneNumber)
	}
}

func TestMemoryRepository_Create_AutoIncrement(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	p1, _ := repo.Create(ctx, "A", "a@test.com", "1")
	p2, _ := repo.Create(ctx, "B", "b@test.com", "2")

	if p2.ID != p1.ID+1 {
		t.Errorf("expected id %d, got %d", p1.ID+1, p2.ID)
	}
}

func TestMemoryRepository_GetByID(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	created, _ := repo.Create(ctx, "Jane", "jane@test.com", "456")

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Name != "Jane" {
		t.Errorf("expected name Jane, got %s", got.Name)
	}
}

func TestMemoryRepository_GetByID_NotFound(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	_, err := repo.GetByID(ctx, 999)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryRepository_Update(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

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

func TestMemoryRepository_Update_NotFound(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	_, err := repo.Update(ctx, 999, "X", "x@x.com", "000")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryRepository_Delete(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	created, _ := repo.Create(ctx, "Del", "del@test.com", "333")

	err := repo.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = repo.GetByID(ctx, created.ID)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryRepository_Delete_NotFound(t *testing.T) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	err := repo.Delete(ctx, 999)
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestMemoryRepository_Close(t *testing.T) {
	repo := NewMemoryRepository()
	if err := repo.Close(); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}
