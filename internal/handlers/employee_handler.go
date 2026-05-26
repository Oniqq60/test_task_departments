package handlers

import (
	"encoding/json"
	"net/http"

	"org-structure-api/internal/models"
	"org-structure-api/internal/repositories"
	"org-structure-api/internal/services"
	"org-structure-api/pkg/logger"
)

type EmployeeHandler struct {
	service *services.EmployeeService
	logger  *logger.Logger
}

func NewEmployeeHandler(service *services.EmployeeService, logger *logger.Logger) *EmployeeHandler {
	return &EmployeeHandler{
		service: service,
		logger:  logger,
	}
}

func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := extractIDFromPath(r.URL.Path, "/departments/")
	if err != nil {
		h.sendError(w, "Invalid department ID", http.StatusBadRequest)
		return
	}

	var req models.CreateEmployeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request body: %v", err)
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	emp, err := h.service.CreateEmployee(r.Context(), id, &req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response := models.EmployeeResponse{
		ID:           emp.ID,
		DepartmentID: emp.DepartmentID,
		FullName:     emp.FullName,
		Position:     emp.Position,
		HiredAt:      emp.HiredAt,
		CreatedAt:    emp.CreatedAt,
	}

	h.sendJSON(w, response, http.StatusCreated)
}

func (h *EmployeeHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch err {
	case repositories.ErrDepartmentNotFound:
		h.sendError(w, "Department not found", http.StatusNotFound)
	case services.ErrEmptyFullName, services.EmptyPosition:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case services.FullNameTooLong, services.PositionTooLong:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	default:
		h.logger.Error("Service error: %v", err)
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *EmployeeHandler) sendJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *EmployeeHandler) sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
