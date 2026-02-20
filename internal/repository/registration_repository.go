package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"event-ticketing/internal/model"
)

// RegistrationRepository handles database operations for registrations
type RegistrationRepository struct {
	db *sql.DB
}

// NewRegistrationRepository creates a new RegistrationRepository
func NewRegistrationRepository(db *sql.DB) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

// CreateRegistration creates a new registration in the database
func (r *RegistrationRepository) CreateRegistration(ctx context.Context, registration *model.Registration) error {
	query := `
		INSERT INTO registrations (event_id, user_name, registered_at)
		VALUES ($1, $2, $3)
		RETURNING id, registered_at`
	
	err := r.db.QueryRowContext(ctx, query, 
		registration.EventID, 
		registration.UserName,
		time.Now(),
	).Scan(&registration.ID, &registration.RegisteredAt)
	
	if err != nil {
		return fmt.Errorf("failed to create registration: %w", err)
	}
	
	return nil
}

// GetRegistrationsByEventID retrieves all registrations for a specific event
func (r *RegistrationRepository) GetRegistrationsByEventID(ctx context.Context, eventID int) ([]*model.Registration, error) {
	query := `
		SELECT id, event_id, user_name, registered_at
		FROM registrations
		WHERE event_id = $1
		ORDER BY registered_at ASC`
	
	rows, err := r.db.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations: %w", err)
	}
	defer rows.Close()
	
	var registrations []*model.Registration
	for rows.Next() {
		var registration model.Registration
		err := rows.Scan(
			&registration.ID,
			&registration.EventID,
			&registration.UserName,
			&registration.RegisteredAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan registration: %w", err)
		}
		registrations = append(registrations, &registration)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating registrations: %w", err)
	}
	
	return registrations, nil
}

// CheckUserRegistered checks if a user is already registered for an event
func (r *RegistrationRepository) CheckUserRegistered(ctx context.Context, eventID int, userName string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM registrations 
			WHERE event_id = $1 AND user_name = $2
		)`
	
	var exists bool
	err := r.db.QueryRowContext(ctx, query, eventID, userName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user registration: %w", err)
	}
	
	return exists, nil
}

// CreateRegistrationWithTx creates a registration within a transaction
func (r *RegistrationRepository) CreateRegistrationWithTx(ctx context.Context, tx *sql.Tx, registration *model.Registration) error {
	query := `
		INSERT INTO registrations (event_id, user_name, registered_at)
		VALUES ($1, $2, $3)
		RETURNING id, registered_at`
	
	err := tx.QueryRowContext(ctx, query, 
		registration.EventID, 
		registration.UserName,
		time.Now(),
	).Scan(&registration.ID, &registration.RegisteredAt)
	
	if err != nil {
		return fmt.Errorf("failed to create registration: %w", err)
	}
	
	return nil
}

// CheckUserRegisteredWithTx checks if a user is already registered for an event within a transaction
func (r *RegistrationRepository) CheckUserRegisteredWithTx(ctx context.Context, tx *sql.Tx, eventID int, userName string) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM registrations 
			WHERE event_id = $1 AND user_name = $2
		)`
	
	var exists bool
	err := tx.QueryRowContext(ctx, query, eventID, userName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user registration: %w", err)
	}
	
	return exists, nil
}

// GetRegistrationCountWithTx gets the current registration count for an event within a transaction
func (r *RegistrationRepository) GetRegistrationCountWithTx(ctx context.Context, tx *sql.Tx, eventID int) (int, error) {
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
