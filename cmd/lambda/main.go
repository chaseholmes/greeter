package main

import (
	"log"
	"net"

	pb_helloworld "go-grpc-inter-service/api/proto/helloworld"
	pb_inter_service "go-grpc-inter-service/api/proto/inter_service"
	"go-grpc-inter-service/internal/handler"

	"google.golang.org/grpc"
)

const (
	port = ":50051"
)

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()

	// Register both the Greeter service and the InterService.
	// A single gRPC server can host multiple services.
	pb_helloworld.RegisterGreeterServer(s, handler.NewGreeterServer())
	pb_inter_service.RegisterInterServiceServer(s, handler.NewInterServiceServer())

	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
