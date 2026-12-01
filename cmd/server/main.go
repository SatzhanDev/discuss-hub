package main

import (
	"discuss-hub/internal/db"
	"log"
	"net/http"
)

func main() {
	database, err := db.Open("forum.db")
	if err != nil {
		log.Fatalf("Database init failed: %v", err)
	}
	defer database.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("discuss-hub is alive"))
	})

	addr := ":8080"
	log.Printf("Starting server on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
