# Dockerfile

# ---- Builder Stage ----
FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git protobuf protobuf-dev
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2

# Copy the greeter and helloworld project source code.
COPY greeter ./greeter
COPY helloworld ./helloworld

# Copy go.mod and go.sum to the root of the WORKDIR
COPY greeter/go.mod ./greeter/go.mod
COPY greeter/go.sum ./greeter/go.sum

# Adjust go mod download to operate on the greeter module
RUN cd greeter && go mod download

# Generate Go code from inter_service.proto


# Compile the binary for the local gRPC server.
# Change WORKDIR to the module root before building
WORKDIR /app/greeter
RUN CGO_ENABLED=0 go build -o /app/server ./cmd/server

# ---- Runner Stage ----
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 50051

ENTRYPOINT [ "/app/server" ]