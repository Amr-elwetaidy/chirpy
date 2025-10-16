package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Amr-elwetaidy/chirpy/internal/database"
	"github.com/Amr-elwetaidy/chirpy/internal/handlers"
	"github.com/Amr-elwetaidy/chirpy/internal/middleware"
	"github.com/Amr-elwetaidy/chirpy/internal/types"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const (
	port         = "8080"
	filepathRoot = "."
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL not set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	queries := database.New(db)

	tokenSecret := os.Getenv("JWT_SECRET")
	if tokenSecret == "" {
		log.Fatal("JWT_SECRET not set")
	}

	cfg := &types.ApiConfig{
		Status:      "dev",
		Db:          queries,
		TokenSecret: tokenSecret,
	}

	handler := handlers.NewHandler(cfg)
	authMiddleware := middleware.NewMiddleware(cfg)

	mux := http.NewServeMux()

	fsHandler := http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot)))
	mux.Handle("/app/", handler.MiddlewareMetricsInc(fsHandler))

	mux.HandleFunc("GET /admin/metrics", handler.MetricsHandler)
	mux.HandleFunc("GET /api/healthz", handlers.ReadinessHandler)
	mux.HandleFunc("POST /admin/reset", handler.ResetHandler)

	mux.HandleFunc("POST /api/users", handler.CreateUserHandler)
	mux.HandleFunc("POST /api/login", handler.LoginHandler)
	mux.HandleFunc("POST /api/refresh", handler.RefreshTokenHandler)
	mux.HandleFunc("POST /api/revoke", handler.RevokeTokenHandler)

	mux.Handle("POST /api/chirps", authMiddleware.AuthMiddleware(http.HandlerFunc(handler.CreateChirpHandler)))
	mux.Handle("GET /api/chirps", authMiddleware.AuthMiddleware(http.HandlerFunc(handler.GetChirpsHandler)))
	mux.Handle("GET /api/chirps/{id}", authMiddleware.AuthMiddleware(http.HandlerFunc(handler.GetChirpHandler)))
	mux.Handle("DELETE /api/chirps/{id}", authMiddleware.AuthMiddleware(http.HandlerFunc(handler.DeleteChirpHandler)))

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(srv.ListenAndServe())
}
