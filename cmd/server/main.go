package main

import (
	"log"
	"net/http"
	"os"

	"go_developer_portfolio/internal/server"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9201"
	}
	srv := server.New()
	log.Printf("Starting server on :%s", port)
	if err := http.ListenAndServe(":"+port, srv); err != nil {
		log.Fatalf("could not start server: %v\n", err)
	}
}
