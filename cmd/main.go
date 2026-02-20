package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"event-ticketing/internal/handler"
	"event-ticketing/internal/repository"
	"event-ticketing/internal/service"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection
	//dbURL := getEnv("DATABASE_URL", "postgres://postgres:password@localhost/eventticketing?sslmode=disable")
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:snehalb@localhost/eventticketing?sslmode=disable")
	
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()
	
	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}
	
	log.Println("Successfully connected to database")
	
	// Initialize repositories
	eventRepo := repository.NewEventRepository(db)
	registrationRepo := repository.NewRegistrationRepository(db)
	
	// Initialize services
	eventService := service.NewEventService(eventRepo)
	registrationService := service.NewRegistrationService(eventRepo, registrationRepo, db)
	
	// Initialize handlers
	eventHandler := handler.NewEventHandler(eventService, registrationService)
	registrationHandler := handler.NewRegistrationHandler(registrationService, eventService)
	
	// Setup routes
	mux := http.NewServeMux()
	
	// Event routes
	mux.HandleFunc("/events", handleEvents(eventHandler))
	mux.HandleFunc("/events/", handleEventByID(eventHandler, registrationHandler))
	
	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy", "timestamp": "` + time.Now().Format(time.RFC3339) + `"}`))
	})
	
	// Setup server
	server := &http.Server{
		Addr:         getEnv("PORT", ":8080"),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()
	
	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	
	// Create a deadline for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
	
	log.Println("Server exited")
}

// handleEvents handles requests to /events
func handleEvents(eventHandler *handler.EventHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			eventHandler.CreateEvent(w, r)
		case http.MethodGet:
			eventHandler.GetEvents(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// handleEventByID handles requests to /events/{id} and /events/{id}/*
func handleEventByID(eventHandler *handler.EventHandler, registrationHandler *handler.RegistrationHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if it's a registration endpoint
		if len(r.URL.Path) > len("/events/") {
			suffix := r.URL.Path[len("/events/"):]
			if len(suffix) > 0 {
				// Find the first '/' after the ID
				for i, char := range suffix {
					if char == '/' {
						idStr := suffix[:i]
						endpoint := suffix[i:]
						
						// Validate ID
						if idStr == "" {
							http.Error(w, "Invalid event ID", http.StatusBadRequest)
							return
						}
						
						switch endpoint {
						case "/register":
							if r.Method == http.MethodPost {
								registrationHandler.RegisterForEvent(w, r)
							} else {
								http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
							}
							return
						case "/registrations":
							if r.Method == http.MethodGet {
								registrationHandler.GetRegistrations(w, r)
							} else {
								http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
							}
							return
						}
						break
					}
				}
			}
		}
		
		// Handle event-specific requests
		switch r.Method {
		case http.MethodGet:
			eventHandler.GetEvent(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
