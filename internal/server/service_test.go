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

func newTestService() *PersonService {
	repo := repository.NewMemoryRepository()
	return NewPersonService(zerolog.Nop(), repo)
}

func TestCreate_Success(t *testing.T) {
	svc := newTestService()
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
	svc := newTestService()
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
	svc := newTestService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, &pb.CreatePersonRequest{
		Name:        "Jane",
		Email:       "jane@test.com",
		PhoneNumber: "456",
	})

	res, err := svc.Read(ctx, &pb.SinglePersonRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.GetName() != "Jane" {
		t.Errorf("expected name Jane, got %s", res.GetName())
	}
}

func TestRead_NotFound(t *testing.T) {
	svc := newTestService()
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
	svc := newTestService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, &pb.CreatePersonRequest{
		Name:        "Old",
		Email:       "old@test.com",
		PhoneNumber: "111",
	})

	res, err := svc.Update(ctx, &pb.UpdatePersonRequest{
		Id:          created.GetId(),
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

	read, _ := svc.Read(ctx, &pb.SinglePersonRequest{Id: created.GetId()})
	if read.GetName() != "New" {
		t.Errorf("expected updated name New, got %s", read.GetName())
	}
}

func TestUpdate_NotFound(t *testing.T) {
	svc := newTestService()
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
	svc := newTestService()
	ctx := context.Background()

	created, _ := svc.Create(ctx, &pb.CreatePersonRequest{
		Name:        "Del",
		Email:       "del@test.com",
		PhoneNumber: "333",
	})

	res, err := svc.Delete(ctx, &pb.SinglePersonRequest{Id: created.GetId()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.GetResponse() != "Deleted!" {
		t.Errorf("expected Deleted!, got %s", res.GetResponse())
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc := newTestService()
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
