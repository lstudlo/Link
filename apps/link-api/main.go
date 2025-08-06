package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Use the PORT environment variable provided by Cloud Run.
	// Default to 8080 for local development.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Define a simple handler function for the root URL.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from your HRMS Backend!")
	})

	// Start the HTTP server.
	log.Printf("Listening on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
