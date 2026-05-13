package main

import (
	"fmt"
	"log"
	"net/http"
	"url-shortener-go/internal/handler"
	"url-shortener-go/internal/store"
)

func main() {
	const (
		port    = "8080"
		baseUrl = "http://localhost:8080"
	)

	fmt.Printf("🚀 Server is running: %s\n", baseUrl)
	fmt.Println("📋 Endpoints:")
	fmt.Println("   POST /shorten     - Create short URL")
	fmt.Println("   GET  /{code}      - Directing to url")
	fmt.Println("   GET  /info/{code} - Get url information")
	fmt.Println("   GET  /urls        - Get all url list")

	mux := http.NewServeMux()
	s := store.New()
	h := handler.New(s, baseUrl)
	h.RegisterRoutes(mux)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
