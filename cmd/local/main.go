package main

import (
	"log"
	"net/http"
	"os"

	"grok-vercel-connector/internal/mcpserver"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Printf("Grok MCP connector listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mcpserver.NewHandler()))
}
