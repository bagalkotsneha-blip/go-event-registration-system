package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"event-ticketing/internal/model"
	"event-ticketing/internal/service"
)

// EventHandler handles HTTP requests for events
type EventHandler struct {
	eventService        *service.EventService
	registrationService *service.RegistrationService
}

// NewEventHandler creates a new EventHandler
func NewEventHandler(eventService *service.EventService, registrationService *service.RegistrationService) *EventHandler {
	return &EventHandler{
		eventService:        eventService,
		registrationService: registrationService,
	}
}

// CreateEvent handles POST /events
func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req model.CreateEventRequest
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	
	event, err := h.eventService.CreateEvent(r.Context(), &req)
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	
	response := model.APIResponse{
		Success: true,
		Message: "Event created successfully",
		Data:    event,
	}
	
	h.writeJSONResponse(w, http.StatusCreated, response)
}

// GetEvents handles GET /events
func (h *EventHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.eventService.GetAllEventsWithRegistrationCount(r.Context())
	if err != nil {
		h.writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	
	response := model.APIResponse{
		Success: true,
		Data:    events,
	}
	
	h.writeJSONResponse(w, http.StatusOK, response)
}

// GetEvent handles GET /events/{id}
func (h *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id, err := h.extractIDFromPath(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid event ID")
		return
	}
	
	event, err := h.eventService.GetEventWithRegistrationCount(r.Context(), id)
	if err != nil {
		if err.Error() == "event not found" {
			h.writeErrorResponse(w, http.StatusNotFound, "Event not found")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	
	response := model.APIResponse{
		Success: true,
		Data:    event,
	}
	
	h.writeJSONResponse(w, http.StatusOK, response)
}

// RegisterForEvent handles POST /events/{id}/register
func (h *EventHandler) RegisterForEvent(w http.ResponseWriter, r *http.Request) {
	id, err := h.extractIDFromPath(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid event ID")
		return
	}
	
	var req model.RegisterEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	
	registration, err := h.registrationService.RegisterForEvent(r.Context(), id, &req)
	if err != nil {
		switch err.Error() {
		case "event not found":
			h.writeErrorResponse(w, http.StatusNotFound, "Event not found")
		case "event is fully booked":
			h.writeErrorResponse(w, http.StatusConflict, "Event is fully booked")
		case "user is already registered for this event":
			h.writeErrorResponse(w, http.StatusConflict, "User is already registered for this event")
		default:
			h.writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	
	response := model.APIResponse{
		Success: true,
		Message: "Registration successful",
		Data:    registration,
	}
	
	h.writeJSONResponse(w, http.StatusCreated, response)
}

// GetRegistrations handles GET /events/{id}/registrations
func (h *EventHandler) GetRegistrations(w http.ResponseWriter, r *http.Request) {
	id, err := h.extractIDFromPath(r)
	if err != nil {
		h.writeErrorResponse(w, http.StatusBadRequest, "Invalid event ID")
		return
	}
	
	registrations, err := h.registrationService.GetRegistrationsByEventID(r.Context(), id)
	if err != nil {
		if err.Error() == "event not found" {
			h.writeErrorResponse(w, http.StatusNotFound, "Event not found")
			return
		}
		h.writeErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	
	response := model.APIResponse{
		Success: true,
		Data:    registrations,
	}
	
	h.writeJSONResponse(w, http.StatusOK, response)
}

// Helper methods

func (h *EventHandler) extractIDFromPath(r *http.Request) (int, error) {
	// Simple path parsing for /events/{id} and /events/{id}/register
	path := r.URL.Path
	if len(path) < len("/events/") {
		return 0, strconv.ErrSyntax
	}
	
	// Remove /events/ prefix
	idStr := path[len("/events/"):]
	
	// Remove /register or /registrations suffix if present
	if len(idStr) > len("/register") && idStr[len(idStr)-len("/register"):] == "/register" {
		idStr = idStr[:len(idStr)-len("/register")]
	} else if len(idStr) > len("/registrations") && idStr[len(idStr)-len("/registrations"):] == "/registrations" {
		idStr = idStr[:len(idStr)-len("/registrations")]
	}
	
	return strconv.Atoi(idStr)
}

func (h *EventHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (h *EventHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := model.APIResponse{
		Success: false,
		Error:   message,
	}
	h.writeJSONResponse(w, statusCode, response)
}
