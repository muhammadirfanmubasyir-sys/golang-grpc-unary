package client

import (
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/proto"
)

func New(addr string) (*grpc.ClientConn, pb.PersonServiceClient, error) {
	conn, err := grpc.NewClient(
		"passthrough:///"+addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect: %w", err)
	}

	return conn, pb.NewPersonServiceClient(conn), nil
}
