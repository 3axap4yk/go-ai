package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)

	log.Println("HTTP server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
