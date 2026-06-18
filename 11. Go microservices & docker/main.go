package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// Response is a generic JSON response wrapper.
type Response struct {
	Message string `json:"message,omitempty"`
	Status  string `json:"status,omitempty"`
	Time    string `json:"time,omitempty"`
}

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", welcomeHandler)
	http.HandleFunc("/health", healthHandler)

	// TODO: Add a /time endpoint that returns the current UTC time in JSON.
	// TODO (Bonus): Add a /counter endpoint that increments and returns a Redis-backed counter.

	addr := ":" + port
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func welcomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Message: "Hello from the Go microservice!"})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{Status: "healthy", Time: time.Now().UTC().Format(time.RFC3339)})
}
