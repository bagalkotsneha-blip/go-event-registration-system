package service

import (
	"context"
	"errors"
	"fmt"

	"event-ticketing/internal/model"
	"event-ticketing/internal/repository"
)

// EventService handles business logic for events
type EventService struct {
	eventRepo *repository.EventRepository
}

// NewEventService creates a new EventService
func NewEventService(eventRepo *repository.EventRepository) *EventService {
	return &EventService{
		eventRepo: eventRepo,
	}
}

// CreateEvent creates a new event
func (s *EventService) CreateEvent(ctx context.Context, req *model.CreateEventRequest) (*model.Event, error) {
	// Validate request
	if req.Name == "" {
		return nil, errors.New("event name is required")
	}
	if req.Capacity <= 0 {
		return nil, errors.New("capacity must be greater than 0")
	}
	
	event := &model.Event{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	}
	
	err := s.eventRepo.CreateEvent(ctx, event)
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}
	
	return event, nil
}

// GetEvent retrieves an event by ID
func (s *EventService) GetEvent(ctx context.Context, id int) (*model.Event, error) {
	event, err := s.eventRepo.GetEventByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get event: %w", err)
	}
	
	return event, nil
}

// GetAllEvents retrieves all events
func (s *EventService) GetAllEvents(ctx context.Context) ([]*model.Event, error) {
	events, err := s.eventRepo.GetAllEvents(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all events: %w", err)
	}
	
	return events, nil
}

// GetEventWithRegistrationCount retrieves an event with its registration count
func (s *EventService) GetEventWithRegistrationCount(ctx context.Context, id int) (*model.EventWithRegistrationCount, error) {
	event, err := s.eventRepo.GetEventWithRegistrationCount(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get event with registration count: %w", err)
	}
	
	return event, nil
}

// GetAllEventsWithRegistrationCount retrieves all events with their registration counts
func (s *EventService) GetAllEventsWithRegistrationCount(ctx context.Context) ([]*model.EventWithRegistrationCount, error) {
	events, err := s.eventRepo.GetAllEventsWithRegistrationCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all events with registration counts: %w", err)
	}
	
	return events, nil
}
