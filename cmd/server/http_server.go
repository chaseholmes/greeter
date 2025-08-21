package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"go-grpc-inter-service/internal" // Import the new internal package
)

const (
	httpPort = ":8080"
	grpcPort = ":50051" // The gRPC server port (no longer used for greeter's own gRPC)
)

// runHTTPServer starts the HTTP server and handles requests.
func runHTTPServer() {
	router := mux.NewRouter()
	router.HandleFunc("/greeter", greeterHandler).Methods("GET")

	log.Printf("HTTP server listening on port %s", httpPort)
	if err := http.ListenAndServe(httpPort, router); err != nil {
		log.Printf("failed to serve http: %v", err)
		return
	}
}

// greeterHandler handles HTTP requests for the /greeter endpoint.
func greeterHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received HTTP request for /greeter from %s", r.RemoteAddr)

	// Call the internal Call function directly.
	response := internal.Call("HTTP_Client") // Call internal.Call

	// Write the response back to the HTTP client.
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}
