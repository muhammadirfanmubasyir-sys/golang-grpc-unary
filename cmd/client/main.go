package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/internal/client"
	pb "github.com/muhammadirfanmubasyir-sys/golang-grpc-unary/proto"
)

func main() {
	addr := os.Getenv("GRPC_CLIENT_ADDR")
	if addr == "" {
		addr = "localhost:8888"
	}

	conn, svc, err := client.New(addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	fmt.Println("Creating a new person...")
	createRes, err := svc.Create(ctx, &pb.CreatePersonRequest{
		Name:        "John Wick",
		Email:       "john.wick@codeheim.io",
		PhoneNumber: "123-456-7890",
	})
	if err != nil {
		log.Fatalf("Error during Create: %v", err)
	}
	fmt.Printf("Person created: %+v\n", createRes)

	fmt.Println("Reading the person by ID...")
	readRes, err := svc.Read(ctx, &pb.SinglePersonRequest{Id: createRes.GetId()})
	if err != nil {
		log.Fatalf("Error during Read: %v", err)
	}
	fmt.Printf("Person details: %+v\n", readRes)

	fmt.Println("Updating the person's details...")
	updateRes, err := svc.Update(ctx, &pb.UpdatePersonRequest{
		Id:          createRes.GetId(),
		Name:        "Muhammad Irfan Mubasyir",
		Email:       "muhammad.irfan@google.ai",
		PhoneNumber: "987-654-3210",
	})
	if err != nil {
		log.Fatalf("Error during Update: %v", err)
	}
	fmt.Printf("Update response: %s\n", updateRes.GetResponse())

	fmt.Println("Deleting the person by ID...")
	deleteRes, err := svc.Delete(ctx, &pb.SinglePersonRequest{Id: createRes.GetId()})
	if err != nil {
		log.Fatalf("Error during Delete: %v", err)
	}
	fmt.Printf("Delete response: %s\n", deleteRes.GetResponse())
}
