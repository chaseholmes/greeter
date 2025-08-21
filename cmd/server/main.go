package main

import (
	"sync"
)

func main() {
	var wg sync.WaitGroup

	// Start the HTTP server in a goroutine.
	wg.Add(1)
	go func() {
		defer wg.Done()
		runHTTPServer() // Call the new HTTP server function
	}()

	wg.Wait()
}
