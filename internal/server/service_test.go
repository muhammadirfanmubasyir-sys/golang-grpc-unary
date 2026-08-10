package server

import (
	"context"
	"testing"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/repository"
	pb "github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/proto"
)

func newTestService(repo repository.PersonRepository) *PersonService {
	return NewPersonService(zerolog.Nop(), repo)
}

func TestCreate_Success(t *testing.T) {
	repo := &repository.MockRepository{
		CreateFunc: func(ctx context.Context, name, email, phone string) (*repository.Person, error) {
			return &repository.Person{
				ID:          1,
				Name:        name,
				Email:       email,
				PhoneNumber: phone,
			}, nil
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	res, err := svc.Create(ctx, &pb.CreatePersonRequest{
		Name:        "John",
		Email:       "john@test.com",
		PhoneNumber: "123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.GetId() != 1 {
		t.Errorf("expected id 1, got %d", res.GetId())
	}
	if res.GetName() != "John" {
		t.Errorf("expected name John, got %s", res.GetName())
	}
}

func TestCreate_MissingFields(t *testing.T) {
	repo := &repository.MockRepository{}
	svc := newTestService(repo)
	ctx := context.Background()

	tests := []struct {
		name string
		req  *pb.CreatePersonRequest
	}{
		{"missing name", &pb.CreatePersonRequest{Email: "a@b.com", PhoneNumber: "123"}},
		{"missing email", &pb.CreatePersonRequest{Name: "A", PhoneNumber: "123"}},
		{"missing phone", &pb.CreatePersonRequest{Name: "A", Email: "a@b.com"}},
		{"all empty", &pb.CreatePersonRequest{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(ctx, tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			st, ok := status.FromError(err)
			if !ok {
				t.Fatal("expected gRPC status error")
			}
			if st.Code() != codes.InvalidArgument {
				t.Errorf("expected InvalidArgument, got %s", st.Code())
			}
		})
	}
}

func TestRead_Success(t *testing.T) {
	repo := &repository.MockRepository{
		GetByIDFunc: func(ctx context.Context, id int32) (*repository.Person, error) {
			return &repository.Person{
				ID:          1,
				Name:        "Jane",
				Email:       "jane@test.com",
				PhoneNumber: "456",
			}, nil
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	res, err := svc.Read(ctx, &pb.SinglePersonRequest{Id: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.GetName() != "Jane" {
		t.Errorf("expected name Jane, got %s", res.GetName())
	}
}

func TestRead_NotFound(t *testing.T) {
	repo := &repository.MockRepository{
		GetByIDFunc: func(ctx context.Context, id int32) (*repository.Person, error) {
			return nil, repository.ErrNotFound
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	_, err := svc.Read(ctx, &pb.SinglePersonRequest{Id: 999})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}
	if st.Code() != codes.NotFound {
		t.Errorf("expected NotFound, got %s", st.Code())
	}
}

func TestUpdate_Success(t *testing.T) {
	repo := &repository.MockRepository{
		UpdateFunc: func(ctx context.Context, id int32, name, email, phone string) error {
			return nil
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	res, err := svc.Update(ctx, &pb.UpdatePersonRequest{
		Id:          1,
		Name:        "New",
		Email:       "new@test.com",
		PhoneNumber: "222",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.GetResponse() != "Done!" {
		t.Errorf("expected Done!, got %s", res.GetResponse())
	}
}

func TestUpdate_MissingFields(t *testing.T) {
	repo := &repository.MockRepository{}
	svc := newTestService(repo)
	ctx := context.Background()

	tests := []struct {
		name string
		req  *pb.UpdatePersonRequest
	}{
		{"missing name", &pb.UpdatePersonRequest{Id: 1, Email: "a@b.com", PhoneNumber: "123"}},
		{"missing email", &pb.UpdatePersonRequest{Id: 1, Name: "A", PhoneNumber: "123"}},
		{"missing phone", &pb.UpdatePersonRequest{Id: 1, Name: "A", Email: "a@b.com"}},
		{"all empty", &pb.UpdatePersonRequest{Id: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Update(ctx, tt.req)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			st, ok := status.FromError(err)
			if !ok {
				t.Fatal("expected gRPC status error")
			}
			if st.Code() != codes.InvalidArgument {
				t.Errorf("expected InvalidArgument, got %s", st.Code())
			}
		})
	}
}

func TestUpdate_NotFound(t *testing.T) {
	repo := &repository.MockRepository{
		UpdateFunc: func(ctx context.Context, id int32, name, email, phone string) error {
			return repository.ErrNotFound
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	_, err := svc.Update(ctx, &pb.UpdatePersonRequest{
		Id:          999,
		Name:        "X",
		Email:       "x@x.com",
		PhoneNumber: "000",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	st, _ := status.FromError(err)
	if st.Code() != codes.NotFound {
		t.Errorf("expected NotFound, got %s", st.Code())
	}
}

func TestDelete_Success(t *testing.T) {
	repo := &repository.MockRepository{
		DeleteFunc: func(ctx context.Context, id int32) error {
			return nil
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	res, err := svc.Delete(ctx, &pb.SinglePersonRequest{Id: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.GetResponse() != "Deleted!" {
		t.Errorf("expected Deleted!, got %s", res.GetResponse())
	}
}

func TestDelete_NotFound(t *testing.T) {
	repo := &repository.MockRepository{
		DeleteFunc: func(ctx context.Context, id int32) error {
			return repository.ErrNotFound
		},
	}
	svc := newTestService(repo)
	ctx := context.Background()

	_, err := svc.Delete(ctx, &pb.SinglePersonRequest{Id: 999})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	st, _ := status.FromError(err)
	if st.Code() != codes.NotFound {
		t.Errorf("expected NotFound, got %s", st.Code())
	}
}
