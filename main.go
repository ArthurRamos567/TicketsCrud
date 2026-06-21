package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"tickets-crud/pkg"
)

func main() {
	// Load DB config from environment or fallback to defaults
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		host := getEnv("DB_HOST", "localhost")
		port := getEnv("DB_PORT", "5432")
		user := getEnv("DB_USER", "postgres")
		pass := getEnv("DB_PASSWORD", "postgres")
		name := getEnv("DB_NAME", "assistencia_tecnica")
		ssl := getEnv("DB_SSLMODE", "disable")
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", host, user, pass, name, port, ssl)
	}

	// Initialize pkg (DB connection, migrations and validator)
	if err := pkg.Init(dsn); err != nil {
		log.Fatalf("Failed to initialize package: %v", err)
	}

	r := chi.NewRouter()

	// Enable CORS for the Angular dashboard. Origins come from CORS_ORIGINS
	// (comma-separated); the default covers the Angular dev server.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   strings.Split(getEnv("CORS_ORIGINS", "http://localhost:4200"), ","),
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Public routes
	r.Post("/login", pkg.Login)
	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	// Serve uploaded files publicly so attachment links work without a token.
	fileServer := http.FileServer(http.Dir(pkg.UploadDir))
	r.Handle("/uploads/*", http.StripPrefix("/uploads/", fileServer))

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(pkg.AuthMiddleware)

		// File upload (returns metadata used to create an Arquivo)
		r.Post("/upload", pkg.UploadFile)

		// Register routes for the 6 models
		pkg.RegisterUsuarioRoutes(r)
		pkg.RegisterCategoriaRoutes(r)
		pkg.RegisterResponsavelRoutes(r)
		pkg.RegisterTicketRoutes(r)
		pkg.RegisterComentarioRoutes(r)
		pkg.RegisterArquivoRoutes(r)
	})

	port := getEnv("PORT", "8080")
	log.Printf("Starting server on :%s...\n", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return defaultVal
}
