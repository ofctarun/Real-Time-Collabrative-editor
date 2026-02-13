package main

import (
	"collab-editor/internal/db"
	"collab-editor/internal/handlers"
	"collab-editor/internal/repository"
    "collab-editor/internal/ws"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize Database
	database, err := db.Connect()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	if err := db.InitSchema(database); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	// Initialize Repositories and Handlers
	docRepo := repository.NewDocumentRepository(database)
	docHandler := handlers.NewDocumentHandler(docRepo)

    // WebSocket Hub
    hub := ws.NewHub(docRepo)
    go hub.Run()

	// Setup Router
	r := mux.NewRouter()

	// API Routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/documents", docHandler.CreateDocument).Methods("POST")
	api.HandleFunc("/documents", docHandler.ListDocuments).Methods("GET")
	api.HandleFunc("/documents/{documentId}", docHandler.GetDocument).Methods("GET")
	api.HandleFunc("/documents/{documentId}", docHandler.DeleteDocument).Methods("DELETE")
    
    // WebSocket Route
    r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
        ws.ServeWs(hub, w, r)
    })

	// Health Check
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
