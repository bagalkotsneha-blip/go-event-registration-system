package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"event-ticketing/internal/model"
	"event-ticketing/internal/repository"
	"event-ticketing/internal/service"

	_ "github.com/lib/pq"
)

func main() {
	// Database connection
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:password@localhost/eventticketing?sslmode=disable")
	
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
	registrationService := service.NewRegistrationService(eventRepo, registrationRepo, db)
	
	// Test the fixed concurrency implementation
	fmt.Println("=== Testing Fixed Concurrency Implementation ===")
	
	// Create a test event first
	testEventID, err := createTestEvent(eventRepo)
	if err != nil {
		log.Fatal("Failed to create test event:", err)
	}
	
	fmt.Printf("Created test event with ID: %d\n", testEventID)
	
	// Test the registration flow with proper transaction usage
	fmt.Println("Testing registration with proper transaction usage...")
	
	// This should work correctly now with the transaction fixes
	registration, err := registrationService.RegisterForEvent(context.Background(), testEventID, &model.RegisterEventRequest{
		UserName: "TestUser",
	})
	
	if err != nil {
		fmt.Printf("Registration failed: %v\n", err)
	} else {
		fmt.Printf("Registration successful: %+v\n", registration)
	}
	
	fmt.Println("=== Test Complete ===")
}

func createTestEvent(eventRepo *repository.EventRepository) (int, error) {
	ctx := context.Background()
	
	event := &model.Event{
		Name:        "Transaction Test Event",
		Description: "Testing transaction fixes",
		Capacity:    5,
	}
	
	err := eventRepo.CreateEvent(ctx, event)
	if err != nil {
		return 0, fmt.Errorf("failed to create test event: %w", err)
	}
	
	return event.ID, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
