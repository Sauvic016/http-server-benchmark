package main

import (
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {

		errorResponse := ErrorResponse{Error: ErrorDetails{
			Code:    "NOT_FOUND",
			Message: "Route not found",
		}}

		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(errorResponse)
		return
	}
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func recordHandler(pool *pgxpool.Pool) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {

			errorResponse := ErrorResponse{Error: ErrorDetails{
				Code:    "NOT_FOUND",
				Message: "Route not found",
			}}

			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(errorResponse)
			return
		}
		// check for valid json

		var data map[string]any

		err := json.NewDecoder(r.Body).Decode(&data)
		if err != nil {
			http.Error(w, "Invalid JSON data", http.StatusBadRequest)
			return
		}
		// save to postgres

		var record Record

		err = pool.QueryRow(
			r.Context(),
			`INSERT INTO records (data)
			 VALUES ($1)
			 RETURNING id, data, created_at`,
			data,
		).Scan(&record.ID, &record.Data, &record.CreatedAt)

		if err != nil {
			http.Error(w, "Database operation failed", http.StatusServiceUnavailable)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(record)

	}
}
