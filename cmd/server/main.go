package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"example.com/hello-world/internal/handlers"
)

func main() {
	host := getenv("HOST", "0.0.0.0")
	port := getenv("PORT", "8080")
	addr := net.JoinHostPort(host, port)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.Home)
	mux.HandleFunc("/api/hello", handlers.HelloAPI)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on http://%s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
