package main

import (
	"log"
	"net/http"
	"os"

	"agilesoftoffice/im-backend/internal"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env if present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system env vars")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET env var required")
	}

	store := internal.NewInMemoryStore()
	hub := internal.NewHub()
	go hub.Run()

	h := internal.NewHandler(store, hub, []byte(secret))

	r := mux.NewRouter()

	// Auth
	r.HandleFunc("/signup", h.Signup).Methods("POST")
	r.HandleFunc("/login", h.Login).Methods("POST")

	// Channels
	r.Handle("/channels", h.AuthMiddleware(http.HandlerFunc(h.CreateChannel))).Methods("POST")
	r.HandleFunc("/channels", h.ListChannels).Methods("GET")

	// Messages (REST)
	r.Handle("/channels/{id}/messages", h.AuthMiddleware(http.HandlerFunc(h.PostMessageREST))).Methods("POST")
	r.HandleFunc("/channels/{id}/messages", h.GetMessages).Methods("GET")

	// WebSocket endpoint
	r.HandleFunc("/ws", h.ServeWS)

	log.Printf("listening on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
