package main

import (
	"fmt"      // les prints
	"log"      // log error
	"net/http" // lib web
	"os"       // lib env

	"hypertube/internal/api"            // les handlers
	"hypertube/internal/store/postgres" // la BDD

	"github.com/go-chi/chi/v5"            // routeur (mieux que net/http)
	"github.com/go-chi/chi/v5/middleware" // outils du routeur (Logger, Recoverer)
	"github.com/joho/godotenv"            // pour lire le .env
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize Database
	dbService := postgres.New()
	defer dbService.Close()

	// Initialize Schema
	if err := dbService.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	// Check DB Health
	fmt.Println("Database Status:", dbService.Health()["status"])

	// Initialize Repositories & Handlers
	userRepo := postgres.NewUserRepository(dbService.GetDB())
	authHandler := api.NewAuthHandler(userRepo)

	// Router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// API Routes
	r.Post("/auth/register", authHandler.Register)
	r.Post("/auth/login", authHandler.Login)

	// Serve static files (CSS, JS)
	fs := http.FileServer(http.Dir("./static"))
	r.Handle("/static/*", http.StripPrefix("/static/", fs))

	// Home Route
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Hypertube (Go Backend)! DB Connected."))
	})

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("Server starting on http://localhost:%s\n", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}
