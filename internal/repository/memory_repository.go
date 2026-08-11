package repository

import (
	"context"
	"sync"
)

type MemoryRepository struct {
	store  map[int32]Person
	mu     sync.RWMutex
	nextID int32
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		store:  make(map[int32]Person),
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(_ context.Context, name, email, phone string) (*Person, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p := Person{
		ID:          r.nextID,
		Name:        name,
		Email:       email,
		PhoneNumber: phone,
	}
	r.store[r.nextID] = p
	r.nextID++

	return &p, nil
}

func (r *MemoryRepository) GetByID(_ context.Context, id int32) (*Person, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.store[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (r *MemoryRepository) Update(_ context.Context, id int32, name, email, phone string) (*Person, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.store[id]
	if !ok {
		return nil, ErrNotFound
	}

	p.Name = name
	p.Email = email
	p.PhoneNumber = phone
	r.store[id] = p

	return &p, nil
}

func (r *MemoryRepository) Delete(_ context.Context, id int32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.store[id]; !ok {
		return ErrNotFound
	}

	delete(r.store, id)
	return nil
}

func (r *MemoryRepository) Close() error {
	return nil
}
