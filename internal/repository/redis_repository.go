package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	personKeyPrefix = "person:"
	personSeqKey    = "person:next_id"
	defaultTimeout  = 5 * time.Second
)

type RedisRepository struct {
	client *redis.Client
}

func NewRedisRepository(addr, password string, db int) (*RedisRepository, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     10,
		MinIdleConns: 2,
		PoolTimeout:  30 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	return &RedisRepository{client: client}, nil
}

func (r *RedisRepository) Create(ctx context.Context, name, email, phone string) (*Person, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	id, err := r.client.Incr(ctx, personSeqKey).Result()
	if err != nil {
		return nil, fmt.Errorf("redis incr: %w", err)
	}

	p := &Person{
		ID:          int32(id),
		Name:        name,
		Email:       email,
		PhoneNumber: phone,
	}

	key := personKeyPrefix + strconv.FormatInt(id, 10)
	err = r.client.HSet(ctx, key,
		"id", p.ID,
		"name", p.Name,
		"email", p.Email,
		"phone_number", p.PhoneNumber,
	).Err()
	if err != nil {
		return nil, fmt.Errorf("redis hset: %w", err)
	}

	return p, nil
}

func (r *RedisRepository) GetByID(ctx context.Context, id int32) (*Person, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	key := personKeyPrefix + strconv.FormatInt(int64(id), 10)
	data, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("redis hgetall: %w", err)
	}

	if len(data) == 0 {
		return nil, ErrNotFound
	}

	return parsePerson(data, id), nil
}

func (r *RedisRepository) Update(ctx context.Context, id int32, name, email, phone string) (*Person, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	key := personKeyPrefix + strconv.FormatInt(int64(id), 10)

	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("redis exists: %w", err)
	}

	if exists == 0 {
		return nil, ErrNotFound
	}

	p := &Person{
		ID:          id,
		Name:        name,
		Email:       email,
		PhoneNumber: phone,
	}

	err = r.client.HSet(ctx, key,
		"name", p.Name,
		"email", p.Email,
		"phone_number", p.PhoneNumber,
	).Err()
	if err != nil {
		return nil, fmt.Errorf("redis hset: %w", err)
	}

	return p, nil
}

func (r *RedisRepository) Delete(ctx context.Context, id int32) error {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	key := personKeyPrefix + strconv.FormatInt(int64(id), 10)
	deleted, err := r.client.Del(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("redis del: %w", err)
	}

	if deleted == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *RedisRepository) Close() error {
	return r.client.Close()
}

func parsePerson(data map[string]string, id int32) *Person {
	p := &Person{ID: id}
	if v, ok := data["name"]; ok {
		p.Name = v
	}
	if v, ok := data["email"]; ok {
		p.Email = v
	}
	if v, ok := data["phone_number"]; ok {
		p.PhoneNumber = v
	}
	return p
}
