package server

import (
	"context"
	"sync"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/proto"
)

type person struct {
	ID          int32
	Name        string
	Email       string
	PhoneNumber string
}

type PersonService struct {
	pb.UnimplementedPersonServiceServer
	logger zerolog.Logger
	store  map[int32]person
	mu     sync.RWMutex
	nextID int32
}

func NewPersonService(logger zerolog.Logger) *PersonService {
	return &PersonService{
		logger: logger,
		store:  make(map[int32]person),
		nextID: 1,
	}
}

func (s *PersonService) Create(ctx context.Context, req *pb.CreatePersonRequest) (*pb.PersonProfileResponse, error) {
	if req.GetName() == "" || req.GetEmail() == "" || req.GetPhoneNumber() == "" {
		s.logger.Warn().Str("name", req.GetName()).Str("email", req.GetEmail()).Msg("create failed: missing fields")
		return nil, status.Error(codes.InvalidArgument, "name, email, and phoneNumber are required")
	}

	s.mu.Lock()
	p := person{
		ID:          s.nextID,
		Name:        req.GetName(),
		Email:       req.GetEmail(),
		PhoneNumber: req.GetPhoneNumber(),
	}
	s.store[s.nextID] = p
	s.nextID++
	s.mu.Unlock()

	s.logger.Info().
		Int32("id", p.ID).
		Str("name", p.Name).
		Str("email", p.Email).
		Str("phone", p.PhoneNumber).
		Msg("person created")

	return &pb.PersonProfileResponse{
		Id:          p.ID,
		Name:        p.Name,
		Email:       p.Email,
		PhoneNumber: p.PhoneNumber,
	}, nil
}

func (s *PersonService) Read(ctx context.Context, req *pb.SinglePersonRequest) (*pb.PersonProfileResponse, error) {
	s.mu.RLock()
	p, ok := s.store[req.GetId()]
	s.mu.RUnlock()

	if !ok {
		s.logger.Warn().Int32("id", req.GetId()).Msg("read failed: not found")
		return nil, status.Errorf(codes.NotFound, "person with id %d not found", req.GetId())
	}

	s.logger.Info().Int32("id", p.ID).Str("name", p.Name).Msg("person read")

	return &pb.PersonProfileResponse{
		Id:          p.ID,
		Name:        p.Name,
		Email:       p.Email,
		PhoneNumber: p.PhoneNumber,
	}, nil
}

func (s *PersonService) Update(ctx context.Context, req *pb.UpdatePersonRequest) (*pb.SuccessResponse, error) {
	if req.GetName() == "" || req.GetEmail() == "" || req.GetPhoneNumber() == "" {
		s.logger.Warn().Int32("id", req.GetId()).Msg("update failed: missing fields")
		return nil, status.Error(codes.InvalidArgument, "name, email, and phoneNumber are required")
	}

	s.mu.Lock()
	p, ok := s.store[req.GetId()]
	if !ok {
		s.mu.Unlock()
		s.logger.Warn().Int32("id", req.GetId()).Msg("update failed: not found")
		return nil, status.Errorf(codes.NotFound, "person with id %d not found", req.GetId())
	}

	p.Name = req.GetName()
	p.Email = req.GetEmail()
	p.PhoneNumber = req.GetPhoneNumber()
	s.store[p.ID] = p
	s.mu.Unlock()

	s.logger.Info().
		Int32("id", p.ID).
		Str("name", p.Name).
		Str("email", p.Email).
		Str("phone", p.PhoneNumber).
		Msg("person updated")

	return &pb.SuccessResponse{Response: "Done!"}, nil
}

func (s *PersonService) Delete(ctx context.Context, req *pb.SinglePersonRequest) (*pb.SuccessResponse, error) {
	s.mu.Lock()
	_, ok := s.store[req.GetId()]
	if !ok {
		s.mu.Unlock()
		s.logger.Warn().Int32("id", req.GetId()).Msg("delete failed: not found")
		return nil, status.Errorf(codes.NotFound, "person with id %d not found", req.GetId())
	}

	delete(s.store, req.GetId())
	s.mu.Unlock()

	s.logger.Info().Int32("id", req.GetId()).Msg("person deleted")

	return &pb.SuccessResponse{Response: "Deleted!"}, nil
}
