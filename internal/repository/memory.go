package repository

import (
	"context"
	"sync"

	"github.com/rs/zerolog"
)

type MemoryRepository struct {
	logger zerolog.Logger
	store  map[int32]*Person
	mu     sync.RWMutex
	nextID int32
}

func NewMemoryRepository(logger zerolog.Logger) *MemoryRepository {
	return &MemoryRepository{
		logger: logger,
		store:  make(map[int32]*Person),
		nextID: 1,
	}
}

func (r *MemoryRepository) Create(ctx context.Context, name, email, phone string) (*Person, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p := &Person{
		ID:          r.nextID,
		Name:        name,
		Email:       email,
		PhoneNumber: phone,
	}
	r.store[r.nextID] = p
	r.nextID++

	r.logger.Info().
		Int32("id", p.ID).
		Str("name", p.Name).
		Str("email", p.Email).
		Msg("person created in memory")

	return p, nil
}

func (r *MemoryRepository) GetByID(ctx context.Context, id int32) (*Person, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.store[id]
	if !ok {
		return nil, ErrNotFound
	}

	return p, nil
}

func (r *MemoryRepository) Update(ctx context.Context, id int32, name, email, phone string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.store[id]
	if !ok {
		return ErrNotFound
	}

	p.Name = name
	p.Email = email
	p.PhoneNumber = phone

	r.logger.Info().
		Int32("id", p.ID).
		Str("name", p.Name).
		Str("email", p.Email).
		Msg("person updated in memory")

	return nil
}

func (r *MemoryRepository) Delete(ctx context.Context, id int32) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.store[id]; !ok {
		return ErrNotFound
	}

	delete(r.store, id)

	r.logger.Info().Int32("id", id).Msg("person deleted from memory")

	return nil
}

func (r *MemoryRepository) Ping(ctx context.Context) error {
	return nil
}

func (r *MemoryRepository) Close() error {
	return nil
}
