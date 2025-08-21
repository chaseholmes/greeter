package internal

import (
	"context"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	hw "go-grpc-hello-world/api/proto" // Import helloworld's proto package
)

const (
	helloworldGRPCAddress = "helloworld:50051" // Use service name for Docker Compose
)

// Call invokes the helloworld.Greeting function via gRPC.
func Call(projectName string) string {
	// Set up a connection to the helloworld gRPC server.
	conn, err := grpc.Dial(helloworldGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("Failed to connect to helloworld gRPC server: %v", err)
		return "Error: Could not connect to helloworld service."
	}
	defer conn.Close()

	client := hw.NewGreeterClient(conn)

	// Call the SayHello method on the helloworld service.
	req := &hw.HelloRequest{Name: projectName}
	res, err := client.SayHello(context.Background(), req)
	if err != nil {
		log.Printf("Failed to call helloworld gRPC service: %v", err)
		return "Error: Could not call helloworld service."
	}

	return res.GetMessage()
}