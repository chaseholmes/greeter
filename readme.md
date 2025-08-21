# Go gRPC "Hello, World" Microservice

This project is a complete, production-ready Go microservice that demonstrates a "Hello, World" gRPC application. It is designed with a clean separation of concerns and is structured for two distinct deployment targets:
1.  **Local Development**: A standard gRPC server that can be run easily using Docker.
2.  **Serverless Cloud Deployment**: An AWS Lambda handler for cost-effective, scalable cloud deployment.

## Project Structure

/go-grpc-hello-world
├── api/
│   └── proto/
│       └── helloworld.proto  # gRPC service definition
├── cmd/
│   ├── lambda/
│   │   └── main.go           # Entrypoint for AWS Lambda
│   └── server/
│       └── main.go           # Entrypoint for local Docker server
├── internal/
│   ├── handler/
│   │   └── handler.go        # gRPC request handler
│   └── helloworld/
│       └── hello.go          # Core business logic
├── Dockerfile                # For building the local server image
├── docker-compose.yml        # For running the local environment
├── go.mod
├── go.sum
└── README.md


## How to Run Locally

The local environment is managed by Docker and Docker Compose, ensuring a consistent and reproducible setup.

### Prerequisites

* Docker
* Docker Compose

### Steps

1.  **Build and Run the Container:**
    Open your terminal in the project root and run the following command:

    ```bash
    docker-compose up --build
    ```

    This command will:
    - Build the Docker image using the multi-stage `Dockerfile`.
    - Install dependencies and compile the gRPC server binary.
    - Start a container running the `greeter-service`.

2.  **Verify:**
    The gRPC server will be listening on `localhost:50051`. You can now connect to it with any gRPC client (e.g., `grpcurl`, Postman, or a custom client).

## How to Prepare for Cloud Deployment

The binary for serverless deployment (AWS Lambda) is different from the one used for the local server. It must be compiled specifically for the Lambda runtime environment.

### Steps

1.  **Compile the Lambda Binary:**
    Run the following command in your terminal. This cross-compiles the Go code in `cmd/lambda/` for a Linux environment, which is what AWS Lambda uses.

    ```bash
    CGO_ENABLED=0 GOOS=linux go build -o bootstrap ./cmd/lambda/main.go
    ```

    - `CGO_ENABLED=0`: Disables Cgo to produce a static binary.
    - `GOOS=linux`: Specifies the target operating system.
    - `-o bootstrap`: The output binary **must** be named `bootstrap` for an AWS Lambda custom runtime.

2.  **Create the Deployment Package:**
    The final artifact for deployment is a `.zip` file containing the `bootstrap` executable.

    ```bash
    zip deployment.zip bootstrap
    ```

3.  **Deploy to AWS Lambda:**
    You can now upload `deployment.zip` to your AWS Lambda function. Configure the function to use a "Custom runtime on Amazon Linux 2" and set up an API Gateway trigger to invoke it.
