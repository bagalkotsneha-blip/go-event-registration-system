package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"event-ticketing/internal/model"
	"event-ticketing/internal/repository"
)

// RegistrationService handles business logic for registrations
type RegistrationService struct {
	eventRepo        *repository.EventRepository
	registrationRepo *repository.RegistrationRepository
	db               *sql.DB
}

// NewRegistrationService creates a new RegistrationService
func NewRegistrationService(
	eventRepo *repository.EventRepository,
	registrationRepo *repository.RegistrationRepository,
	db *sql.DB,
) *RegistrationService {
	return &RegistrationService{
		eventRepo:        eventRepo,
		registrationRepo: registrationRepo,
		db:               db,
	}
}

// RegisterForEvent registers a user for an event with proper concurrency control
func (s *RegistrationService) RegisterForEvent(ctx context.Context, eventID int, req *model.RegisterEventRequest) (*model.Registration, error) {
	// Validate request
	if req.UserName == "" {
		return nil, errors.New("user name is required")
	}
	
	// Start a database transaction for atomicity
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	// Ensure rollback happens in case of any error
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()
	
	// CRITICAL: Lock the event row for update to prevent race conditions
	// This ensures that no two concurrent registrations can read the same capacity
	// and both proceed to register, causing overbooking
	event, err := s.eventRepo.GetEventForUpdate(ctx, tx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to lock event: %w", err)
	}
	
	// Check if user is already registered for this event
	alreadyRegistered, err := s.registrationRepo.CheckUserRegisteredWithTx(ctx, tx, eventID, req.UserName)
	if err != nil {
		return nil, fmt.Errorf("failed to check user registration: %w", err)
	}
	if alreadyRegistered {
		return nil, errors.New("user is already registered for this event")
	}
	
	// Get current registration count within the same transaction
	// This count is accurate because we're holding the lock on the event
	currentCount, err := s.eventRepo.GetRegistrationCountWithTx(ctx, tx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current registration count: %w", err)
	}
	
	// Check if capacity is exceeded
	// This check happens within the transaction while holding the lock,
	// ensuring no race condition can occur
	if currentCount >= event.Capacity {
		return nil, errors.New("event is fully booked")
	}
	
	// Create the registration
	registration := &model.Registration{
		EventID:  eventID,
		UserName: req.UserName,
	}
	
	err = s.registrationRepo.CreateRegistrationWithTx(ctx, tx, registration)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration: %w", err)
	}
	
	// Commit the transaction - this makes the registration permanent
	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	
	return registration, nil
}

// GetRegistrationsByEventID retrieves all registrations for an event
func (s *RegistrationService) GetRegistrationsByEventID(ctx context.Context, eventID int) ([]*model.Registration, error) {
	// First check if the event exists
	_, err := s.eventRepo.GetEventByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("event not found: %w", err)
	}
	
	registrations, err := s.registrationRepo.GetRegistrationsByEventID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations: %w", err)
	}
	
	return registrations, nil
}
