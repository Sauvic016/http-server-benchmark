package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

type Record struct {
	ID        int64          `json:"id"`
	Data      map[string]any `json:"data"`
	CreatedAt time.Time      `json:"created_at"`
}

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded")
	}

	pool, err := createPool()
	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	if err := initializeDatabase(pool); err != nil {
		log.Fatal(err)
	}

	log.Println("PostgreSQL connected successfully")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/records", recordHandler(pool))

	log.Println("Server listening on port", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
