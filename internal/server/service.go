package server

import (
	"context"

	"github.com/rs/zerolog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/repository"
	pb "github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/proto"
)

type PersonService struct {
	pb.UnimplementedPersonServiceServer
	logger zerolog.Logger
	repo   repository.PersonRepository
}

func NewPersonService(logger zerolog.Logger, repo repository.PersonRepository) *PersonService {
	return &PersonService{
		logger: logger,
		repo:   repo,
	}
}

func (s *PersonService) Create(ctx context.Context, req *pb.CreatePersonRequest) (*pb.PersonProfileResponse, error) {
	if req.GetName() == "" || req.GetEmail() == "" || req.GetPhoneNumber() == "" {
		s.logger.Warn().Str("name", req.GetName()).Str("email", req.GetEmail()).Msg("create failed: missing fields")
		return nil, status.Error(codes.InvalidArgument, "name, email, and phoneNumber are required")
	}

	p, err := s.repo.Create(ctx, req.GetName(), req.GetEmail(), req.GetPhoneNumber())
	if err != nil {
		s.logger.Error().Err(err).Msg("create failed: repository error")
		return nil, status.Error(codes.Internal, "failed to create person")
	}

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
	p, err := s.repo.GetByID(ctx, req.GetId())
	if err != nil {
		if err == repository.ErrNotFound {
			s.logger.Warn().Int32("id", req.GetId()).Msg("read failed: not found")
			return nil, status.Errorf(codes.NotFound, "person with id %d not found", req.GetId())
		}
		s.logger.Error().Err(err).Msg("read failed: repository error")
		return nil, status.Error(codes.Internal, "failed to read person")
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

	_, err := s.repo.Update(ctx, req.GetId(), req.GetName(), req.GetEmail(), req.GetPhoneNumber())
	if err != nil {
		if err == repository.ErrNotFound {
			s.logger.Warn().Int32("id", req.GetId()).Msg("update failed: not found")
			return nil, status.Errorf(codes.NotFound, "person with id %d not found", req.GetId())
		}
		s.logger.Error().Err(err).Msg("update failed: repository error")
		return nil, status.Error(codes.Internal, "failed to update person")
	}

	s.logger.Info().
		Int32("id", req.GetId()).
		Str("name", req.GetName()).
		Str("email", req.GetEmail()).
		Str("phone", req.GetPhoneNumber()).
		Msg("person updated")

	return &pb.SuccessResponse{Response: "Done!"}, nil
}

func (s *PersonService) Delete(ctx context.Context, req *pb.SinglePersonRequest) (*pb.SuccessResponse, error) {
	err := s.repo.Delete(ctx, req.GetId())
	if err != nil {
		if err == repository.ErrNotFound {
			s.logger.Warn().Int32("id", req.GetId()).Msg("delete failed: not found")
			return nil, status.Errorf(codes.NotFound, "person with id %d not found", req.GetId())
		}
		s.logger.Error().Err(err).Msg("delete failed: repository error")
		return nil, status.Error(codes.Internal, "failed to delete person")
	}

	s.logger.Info().Int32("id", req.GetId()).Msg("person deleted")

	return &pb.SuccessResponse{Response: "Deleted!"}, nil
}
