package repository

import "context"

type MockRepository struct {
	CreateFunc  func(ctx context.Context, name, email, phone string) (*Person, error)
	GetByIDFunc func(ctx context.Context, id int32) (*Person, error)
	UpdateFunc  func(ctx context.Context, id int32, name, email, phone string) error
	DeleteFunc  func(ctx context.Context, id int32) error
	PingFunc    func(ctx context.Context) error
	CloseFunc   func() error
}

func (m *MockRepository) Create(ctx context.Context, name, email, phone string) (*Person, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, name, email, phone)
	}
	return nil, nil
}

func (m *MockRepository) GetByID(ctx context.Context, id int32) (*Person, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockRepository) Update(ctx context.Context, id int32, name, email, phone string) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, id, name, email, phone)
	}
	return nil
}

func (m *MockRepository) Delete(ctx context.Context, id int32) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockRepository) Ping(ctx context.Context) error {
	if m.PingFunc != nil {
		return m.PingFunc(ctx)
	}
	return nil
}

func (m *MockRepository) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}
