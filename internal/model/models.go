package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Event represents an event in the system
type Event struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Capacity    int       `json:"capacity" db:"capacity"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Registration represents a user registration for an event
type Registration struct {
	ID           int       `json:"id" db:"id"`
	EventID      int       `json:"event_id" db:"event_id"`
	UserName     string    `json:"user_name" db:"user_name"`
	RegisteredAt time.Time `json:"registered_at" db:"registered_at"`
}

// CreateEventRequest represents the request to create an event
type CreateEventRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity" validate:"required,min=1"`
}

// RegisterEventRequest represents the request to register for an event
type RegisterEventRequest struct {
	UserName string `json:"user_name" validate:"required"`
}

// EventWithRegistrationCount represents an event with its current registration count
type EventWithRegistrationCount struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Capacity          int    `json:"capacity"`
	CreatedAt         string `json:"created_at"`
	RegistrationCount int    `json:"registration_count"`
	AvailableSpots    int    `json:"available_spots"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Value implements the driver.Valuer interface for time.Time
func (t Event) Value() (driver.Value, error) {
	return json.Marshal(t)
}

// Scan implements the sql.Scanner interface for Event
func (t *Event) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, t)
	case string:
		return json.Unmarshal([]byte(v), t)
	}
	
	return nil
}
