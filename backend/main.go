package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Register the HTTP endpoints.
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/calculate", calculateHandler)

	log.Println("Server running on port 8080")

	// Start the HTTP server and terminate if startup fails.
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server error:", err)
	}
}

// healthHandler provides a simple server availability check.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is running")
}
