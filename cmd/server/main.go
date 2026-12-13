package main

import (
	"log"
	"net/http"

	"discuss-hub/internal/db"
	"discuss-hub/internal/handlers"
)

func main() {
	database, err := db.Open("forum.db")
	if err != nil {
		log.Fatalf("Database init failed: %v", err)
	}
	defer database.Close()

	app, err := handlers.New(database, "templates", "static")
	if err != nil {
		log.Fatalf("Handlers init failed: %v", err)
	}

	addr := ":8080"
	log.Printf("Starting server on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, app); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
