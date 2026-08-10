package repository

import "context"

type Person struct {
	ID          int32
	Name        string
	Email       string
	PhoneNumber string
}

type PersonRepository interface {
	Create(ctx context.Context, name, email, phone string) (*Person, error)
	GetByID(ctx context.Context, id int32) (*Person, error)
	Update(ctx context.Context, id int32, name, email, phone string) error
	Delete(ctx context.Context, id int32) error
	Ping(ctx context.Context) error
	Close() error
}
