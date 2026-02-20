package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"event-ticketing/internal/model"
)

// EventRepository handles database operations for events
type EventRepository struct {
	db *sql.DB
}

// NewEventRepository creates a new EventRepository
func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

// CreateEvent creates a new event in the database
func (r *EventRepository) CreateEvent(ctx context.Context, event *model.Event) error {
	query := `
		INSERT INTO events (name, description, capacity, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at`
	
	err := r.db.QueryRowContext(ctx, query, 
		event.Name, 
		event.Description, 
		event.Capacity,
		time.Now(),
	).Scan(&event.ID, &event.CreatedAt)
	
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}
	
	return nil
}

// GetEventByID retrieves an event by its ID
func (r *EventRepository) GetEventByID(ctx context.Context, id int) (*model.Event, error) {
	query := `
		SELECT id, name, description, capacity, created_at
		FROM events
		WHERE id = $1`
	
	var event model.Event
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Name,
		&event.Description,
		&event.Capacity,
		&event.CreatedAt,
	)
	
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	
	return &event, nil
}

// GetAllEvents retrieves all events from the database
func (r *EventRepository) GetAllEvents(ctx context.Context) ([]*model.Event, error) {
	query := `
		SELECT id, name, description, capacity, created_at
		FROM events
		ORDER BY created_at DESC`
	
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}
	defer rows.Close()
	
	var events []*model.Event
	for rows.Next() {
		var event model.Event
		err := rows.Scan(
			&event.ID,
			&event.Name,
			&event.Description,
			&event.Capacity,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, &event)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating events: %w", err)
	}
	
	return events, nil
}

// GetEventWithRegistrationCount gets an event with its current registration count
func (r *EventRepository) GetEventWithRegistrationCount(ctx context.Context, id int) (*model.EventWithRegistrationCount, error) {
	query := `
		SELECT 
			e.id, 
			e.name, 
			e.description, 
			e.capacity, 
			e.created_at,
			COALESCE(COUNT(r.id), 0) as registration_count
		FROM events e
		LEFT JOIN registrations r ON e.id = r.event_id
		WHERE e.id = $1
		GROUP BY e.id, e.name, e.description, e.capacity, e.created_at`
	
	var event model.EventWithRegistrationCount
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Name,
		&event.Description,
		&event.Capacity,
		&event.CreatedAt,
		&event.RegistrationCount,
	)
	
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to get event with registration count: %w", err)
	}
	
	event.AvailableSpots = event.Capacity - event.RegistrationCount
	return &event, nil
}

// GetAllEventsWithRegistrationCount gets all events with their registration counts
func (r *EventRepository) GetAllEventsWithRegistrationCount(ctx context.Context) ([]*model.EventWithRegistrationCount, error) {
	query := `
		SELECT 
			e.id, 
			e.name, 
			e.description, 
			e.capacity, 
			e.created_at,
			COALESCE(COUNT(r.id), 0) as registration_count
		FROM events e
		LEFT JOIN registrations r ON e.id = r.event_id
		GROUP BY e.id, e.name, e.description, e.capacity, e.created_at
		ORDER BY e.created_at DESC`
	
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get events with registration counts: %w", err)
	}
	defer rows.Close()
	
	var events []*model.EventWithRegistrationCount
	for rows.Next() {
		var event model.EventWithRegistrationCount
		err := rows.Scan(
			&event.ID,
			&event.Name,
			&event.Description,
			&event.Capacity,
			&event.CreatedAt,
			&event.RegistrationCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event with registration count: %w", err)
		}
		event.AvailableSpots = event.Capacity - event.RegistrationCount
		events = append(events, &event)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating events with registration counts: %w", err)
	}
	
	return events, nil
}

// GetEventForUpdate locks an event row for update (used in registration)
// CRITICAL: This function MUST use the transaction object for proper locking
func (r *EventRepository) GetEventForUpdate(ctx context.Context, tx *sql.Tx, id int) (*model.Event, error) {
	query := `
		SELECT id, name, description, capacity, created_at
		FROM events
		WHERE id = $1
		FOR UPDATE`
	
	var event model.Event
	err := tx.QueryRowContext(ctx, query, id).Scan(
		&event.ID,
		&event.Name,
		&event.Description,
		&event.Capacity,
		&event.CreatedAt,
	)
	
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("event not found")
		}
		return nil, fmt.Errorf("failed to lock event: %w", err)
	}
	
	return &event, nil
}

// GetRegistrationCount gets the current registration count for an event
func (r *EventRepository) GetRegistrationCount(ctx context.Context, eventID int) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM registrations
		WHERE event_id = $1`
	
	var count int
	err := r.db.QueryRowContext(ctx, query, eventID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get registration count: %w", err)
	}
	
	return count, nil
}

// GetRegistrationCountWithTx gets the current registration count for an event within a transaction
// CRITICAL: This function MUST use the transaction object for consistency
func (r *EventRepository) GetRegistrationCountWithTx(ctx context.Context, tx *sql.Tx, eventID int) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM registrations
		WHERE event_id = $1`
	
	var count int
	err := tx.QueryRowContext(ctx, query, eventID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get registration count: %w", err)
	}
	
	return count, nil
}
