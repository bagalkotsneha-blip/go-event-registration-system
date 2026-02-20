package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"event-ticketing/internal/model"
	"event-ticketing/internal/service"
)

// RegistrationHandler handles HTTP requests for registrations
type RegistrationHandler struct {
	registrationService *service.RegistrationService
	eventService        *service.EventService
}

// NewRegistrationHandler creates a new RegistrationHandler
func NewRegistrationHandler(
	registrationService *service.RegistrationService,
	eventService *service.EventService,
) *RegistrationHandler {
	return &RegistrationHandler{
		registrationService: registrationService,
		eventService:        eventService,
	}
}

// RegisterForEvent handles POST /events/{id}/register
func (h *RegistrationHandler) RegisterForEvent(w http.ResponseWriter, r *http.Request) {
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
func (h *RegistrationHandler) GetRegistrations(w http.ResponseWriter, r *http.Request) {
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

func (h *RegistrationHandler) extractIDFromPath(r *http.Request) (int, error) {
	// Simple path parsing for /events/{id}/register and /events/{id}/registrations
	path := r.URL.Path
	if len(path) < len("/events/") {
		return 0, strconv.ErrSyntax
	}
	
	// Remove /events/ prefix
	idStr := path[len("/events/"):]
	
	// Remove /register or /registrations suffix
	if len(idStr) > len("/register") && idStr[len(idStr)-len("/register"):] == "/register" {
		idStr = idStr[:len(idStr)-len("/register")]
	} else if len(idStr) > len("/registrations") && idStr[len(idStr)-len("/registrations"):] == "/registrations" {
		idStr = idStr[:len(idStr)-len("/registrations")]
	}
	
	return strconv.Atoi(idStr)
}

func (h *RegistrationHandler) writeJSONResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (h *RegistrationHandler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := model.APIResponse{
		Success: false,
		Error:   message,
	}
	h.writeJSONResponse(w, statusCode, response)
}
