package main

import (
	"context"
	"log"
	"monolog/internal/ai"
	"monolog/internal/db"
	"monolog/internal/server"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to init DB: %v", err)
	}

	ctx := context.Background()
	aiClient, err := ai.NewClient(ctx)
	if err != nil {
		log.Printf("AI Client error: %v. AI features will be disabled.", err)
	} else {
		defer aiClient.Close()
	}

	app := &server.App{
		DB: database,
		AI: aiClient,
	}

	// Recovery Flow
	if aiClient != nil {
		app.RecoverPendingTasks()
	}

	// Routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.HandleIndex)
	mux.HandleFunc("POST /add", app.HandleAdd)
	mux.HandleFunc("GET /status/{id}", app.HandleStatus)
	mux.HandleFunc("GET /status/{id}/raw", app.HandleStatusRaw)
	mux.HandleFunc("POST /magic-fill", app.HandleMagicFill)
	
	// Serve static files
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
