package main

import (
	"log"
	"net/http"
	"os"

	handler "grok-vercel-connector/api"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/chat", handler.Chat)
	mux.HandleFunc("/api/health", handler.Health)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("Grok connector listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
