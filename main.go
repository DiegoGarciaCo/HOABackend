package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/DiegoGarciaCo/homeOwnersApi/internal/database"
	"github.com/rs/cors"
	_ "github.com/tursodatabase/libsql-client-go/libsql"
	"google.golang.org/api/drive/v3"
)

type apiCfg struct {
	port         string
	db           *database.Queries
	secret       string
	driveService *drive.Service
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("Port not set")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("Database_url not set")
	}

	secret := os.Getenv("TOKEN_SECRET")
	if secret == "" {
		log.Fatal("Token_secret not set")
	}
	authToken := os.Getenv("TURSO_AUTH_TOKEN")
	if authToken == "" {
		log.Fatal("Auth_token not set")
	}

	url := fmt.Sprintf("%s?authToken=%s", dbURL, authToken)

	tursoDB, err := sql.Open("libsql", url)
	if err != nil {
		log.Fatal("Could not connect to database")
	}
	if err := tursoDB.Ping(); err != nil {
		log.Fatalf("Could not ping database: %v", err)
	}
	log.Print("Connected to database")

	dbQueries := database.New(tursoDB)
	service := Authenticate()

	cfg := apiCfg{
		port:         port,
		db:           dbQueries,
		secret:       secret,
		driveService: service,
	}

	corsHandler := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	})

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", cfg.login)
	mux.HandleFunc("POST /api/logout", cfg.logout)
	mux.HandleFunc("POST /api/validate-jwt", cfg.validateJwt)
	mux.HandleFunc("POST /api/refresh", cfg.refresh)
	mux.HandleFunc("GET /api/content", cfg.getContent)
	mux.HandleFunc("GET /api/images", cfg.getImages)
	mux.HandleFunc("PUT /api/update-content", cfg.updateContent)

	handler := corsHandler.Handler(mux)

	srv := &http.Server{
		Addr:        ":" + cfg.port,
		Handler:     handler,
		ReadTimeout: 10 * time.Second,
	}

	log.Printf("Starting server on port %s...", cfg.port)

	log.Fatal(srv.ListenAndServe())

}
