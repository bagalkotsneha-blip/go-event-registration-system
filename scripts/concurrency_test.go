package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

const (
	apiBaseURL = "http://localhost:8080"
)

type Event struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Capacity  int    `json:"capacity"`
	CreatedAt string `json:"created_at"`
}

type Registration struct {
	ID       int    `json:"id"`
	EventID  int    `json:"event_id"`
	UserName string `json:"user_name"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error"`
}

type RegistrationResult struct {
	GoroutineID int
	UserName    string
	Success     bool
	Error       string
	Registration *Registration
}

func main() {
	// Database connection for cleanup
	dbURL := getEnv("DATABASE_URL", "postgres://postgres:password@localhost/eventticketing?sslmode=disable")
	
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()
	
	// Clean up existing data
	cleanupDatabase(db)
	
	// Wait a moment for the server to be ready
	fmt.Println("Waiting for server to be ready...")
	time.Sleep(2 * time.Second)
	
	// Check if server is running
	if !isServerRunning() {
		log.Fatal("Server is not running. Please start the server first: go run cmd/main.go")
	}
	
	fmt.Println("=== Event Registration & Ticketing System Concurrency Simulation ===")
	fmt.Println()
	
	// Step 1: Create an event with capacity = 1
	fmt.Println("Step 1: Creating an event with capacity = 1")
	eventID, err := createTestEvent("Concurrency Test Event", 1)
	if err != nil {
		log.Fatal("Failed to create test event:", err)
	}
	fmt.Printf("Created event with ID: %d\n", eventID)
	fmt.Println()
	
	// Step 2: Spawn 10 goroutines to register simultaneously
	fmt.Println("Step 2: Spawning 10 goroutines to register simultaneously...")
	
	var wg sync.WaitGroup
	results := make(chan RegistrationResult, 10)
	
	// Start 10 goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			userName := fmt.Sprintf("User%d", goroutineID+1)
			
			fmt.Printf("Goroutine %d: Attempting to register %s\n", goroutineID+1, userName)
			
			reg, err := registerForEvent(eventID, userName)
			
			result := RegistrationResult{
				GoroutineID: goroutineID + 1,
				UserName:    userName,
				Success:     err == nil,
				Error:       "",
				Registration: reg,
			}
			
			if err != nil {
				result.Error = err.Error()
			}
			
			results <- result
		}(i)
	}
	
	// Wait for all goroutines to complete
	wg.Wait()
	close(results)
	
	fmt.Println()
	fmt.Println("Step 3: Results:")
	fmt.Println("=============")
	
	// Process and display results
	successCount := 0
	failureCount := 0
	
	for result := range results {
		if result.Success {
			successCount++
			fmt.Printf("✅ Goroutine %d (%s): SUCCESS - Registration ID: %d\n", 
				result.GoroutineID, result.UserName, result.Registration.ID)
		} else {
			failureCount++
			fmt.Printf("❌ Goroutine %d (%s): FAILED - %s\n", 
				result.GoroutineID, result.UserName, result.Error)
		}
	}
	
	fmt.Println()
	fmt.Println("Summary:")
	fmt.Println("========")
	fmt.Printf("Total attempts: %d\n", successCount+failureCount)
	fmt.Printf("Successful registrations: %d\n", successCount)
	fmt.Printf("Failed registrations: %d\n", failureCount)
	
	if successCount == 1 && failureCount == 9 {
		fmt.Println("🎉 SUCCESS: Concurrency control working correctly!")
		fmt.Println("   Only 1 registration succeeded as expected (capacity = 1)")
	} else {
		fmt.Println("⚠️  WARNING: Concurrency control may not be working correctly!")
		fmt.Printf("   Expected 1 success and 9 failures, but got %d successes and %d failures\n", 
			successCount, failureCount)
	}
	
	// Step 4: Verify final state
	fmt.Println()
	fmt.Println("Step 4: Verifying final state...")
	verifyFinalState(eventID)
	
	fmt.Println()
	fmt.Println("=== Simulation Complete ===")
}

func cleanupDatabase(db *sql.DB) {
	fmt.Println("Cleaning up existing data...")
	
	// Delete all registrations and events
	_, err := db.Exec("DELETE FROM registrations")
	if err != nil {
		log.Printf("Warning: Failed to clean up registrations: %v", err)
	}
	
	_, err = db.Exec("DELETE FROM events")
	if err != nil {
		log.Printf("Warning: Failed to clean up events: %v", err)
	}
}

func isServerRunning() bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(apiBaseURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func createTestEvent(name string, capacity int) (int, error) {
	eventData := map[string]interface{}{
		"name":        name,
		"description": "Test event for concurrency simulation",
		"capacity":    capacity,
	}
	
	jsonData, err := json.Marshal(eventData)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal event data: %w", err)
	}
	
	resp, err := http.Post(apiBaseURL+"/events", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return 0, fmt.Errorf("failed to create event: %w", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}
	
	if resp.StatusCode != http.StatusCreated {
		return 0, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}
	
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return 0, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	if !apiResp.Success {
		return 0, fmt.Errorf("API returned error: %s", apiResp.Error)
	}
	
	// Extract event ID from response
	eventDataMap, ok := apiResp.Data.(map[string]interface{})
	if !ok {
		return 0, fmt.Errorf("unexpected data format in response")
	}
	
	eventID, ok := eventDataMap["id"].(float64)
	if !ok {
		return 0, fmt.Errorf("event ID not found in response")
	}
	
	return int(eventID), nil
}

func registerForEvent(eventID int, userName string) (*Registration, error) {
	regData := map[string]string{
		"user_name": userName,
	}
	
	jsonData, err := json.Marshal(regData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal registration data: %w", err)
	}
	
	url := fmt.Sprintf("%s/events/%d/register", apiBaseURL, eventID)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to register: %w", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}
	
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	if !apiResp.Success {
		return nil, fmt.Errorf("registration failed: %s", apiResp.Error)
	}
	
	// Extract registration data
	regDataMap, ok := apiResp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected data format in response")
	}
	
	reg := &Registration{}
	if id, ok := regDataMap["id"].(float64); ok {
		reg.ID = int(id)
	}
	if eventID, ok := regDataMap["event_id"].(float64); ok {
		reg.EventID = int(eventID)
	}
	if userName, ok := regDataMap["user_name"].(string); ok {
		reg.UserName = userName
	}
	
	return reg, nil
}

func verifyFinalState(eventID int) {
	// Get event details
	url := fmt.Sprintf("%s/events/%d", apiBaseURL, eventID)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Failed to get event details: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Failed to read event response: %v\n", err)
		return
	}
	
	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		fmt.Printf("Failed to unmarshal event response: %v\n", err)
		return
	}
	
	if apiResp.Success {
		if eventData, ok := apiResp.Data.(map[string]interface{}); ok {
			fmt.Printf("Event capacity: %v\n", eventData["capacity"])
			fmt.Printf("Current registrations: %v\n", eventData["registration_count"])
			fmt.Printf("Available spots: %v\n", eventData["available_spots"])
		}
	}
	
	// Get registrations list
	regURL := fmt.Sprintf("%s/events/%d/registrations", apiBaseURL, eventID)
	regResp, err := http.Get(regURL)
	if err != nil {
		fmt.Printf("Failed to get registrations: %v\n", err)
		return
	}
	defer regResp.Body.Close()
	
	regBody, err := io.ReadAll(regResp.Body)
	if err != nil {
		fmt.Printf("Failed to read registrations response: %v\n", err)
		return
	}
	
	var regAPIResp APIResponse
	if err := json.Unmarshal(regBody, &regAPIResp); err != nil {
		fmt.Printf("Failed to unmarshal registrations response: %v\n", err)
		return
	}
	
	if regAPIResp.Success {
		if registrations, ok := regAPIResp.Data.([]interface{}); ok {
			fmt.Printf("Total registrations in database: %d\n", len(registrations))
			for i, reg := range registrations {
				if regMap, ok := reg.(map[string]interface{}); ok {
					fmt.Printf("  %d. User: %v, Registered at: %v\n", 
						i+1, regMap["user_name"], regMap["registered_at"])
				}
			}
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
