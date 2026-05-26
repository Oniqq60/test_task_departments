package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"fmt"

	"org-structure-api/internal/models"
	"org-structure-api/internal/repositories"
	"org-structure-api/internal/services"
	"org-structure-api/pkg/logger"
)

func extractIDFromPath(path, prefix string) (int64, error) {
        idStr := strings.TrimPrefix(path, prefix)
        if idStr == "" || idStr[0] == '/' {
                idStr = strings.TrimPrefix(idStr, "/")
        }
        if slashIdx := strings.Index(idStr, "/"); slashIdx != -1 {
                idStr = idStr[:slashIdx]
        }
        if idStr == "" {
                return 0, fmt.Errorf("empty ID")
        }
        return strconv.ParseInt(idStr, 10, 64)
}

type DepartmentHandler struct {
	service *services.DepartmentService
	logger  *logger.Logger
}

func NewDepartmentHandler(service *services.DepartmentService, logger *logger.Logger) *DepartmentHandler {
	return &DepartmentHandler{
		service: service,
		logger:  logger,
	}
}

func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request body: %v", err)
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	dept, err := h.service.CreateDepartment(r.Context(), &req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.sendJSON(w, dept, http.StatusCreated)
}

func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := extractIDFromPath(r.URL.Path, "/departments/")
	if err != nil {
		h.sendError(w, "Invalid department ID", http.StatusBadRequest)
		return
	}

	depth := 1
	includeEmployees := true

	if d := r.URL.Query().Get("depth"); d != "" {
		if parsed, err := strconv.Atoi(d); err == nil {
			depth = parsed
		}
	}

	if ie := r.URL.Query().Get("include_employees"); ie != "" {
		includeEmployees = ie == "true"
	}

	response, err := h.service.GetDepartment(r.Context(), id, depth, includeEmployees)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.sendJSON(w, response, http.StatusOK)
}

func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := extractIDFromPath(r.URL.Path, "/departments/")
	if err != nil {
		h.sendError(w, "Invalid department ID", http.StatusBadRequest)
		return
	}

	var req models.UpdateDepartmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode request body: %v", err)
		h.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	dept, err := h.service.UpdateDepartment(r.Context(), id, &req)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	h.sendJSON(w, dept, http.StatusOK)
}

func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := extractIDFromPath(r.URL.Path, "/departments/")
	if err != nil {
		h.sendError(w, "Invalid department ID", http.StatusBadRequest)
		return
	}

	mode := r.URL.Query().Get("mode")
	
	var reassignToID *int64
	if mode == "reassign" {
		reassignStr := r.URL.Query().Get("reassign_to_department_id")
		if reassignStr == "" {
			h.sendError(w, "reassign_to_department_id is required for reassign mode", http.StatusBadRequest)
			return
		}
		parsed, err := strconv.ParseInt(reassignStr, 10, 64)
		if err != nil {
			h.sendError(w, "Invalid reassign_to_department_id", http.StatusBadRequest)
			return
		}
		reassignToID = &parsed
	}

	if err := h.service.DeleteDepartment(r.Context(), id, mode, reassignToID); err != nil {
		h.handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *DepartmentHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch err {
	case repositories.ErrDepartmentNotFound:
		h.sendError(w, "Department not found", http.StatusNotFound)
	case services.ErrEmptyName, services.ErrNameTooLong:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case services.ErrDuplicateName:
		h.sendError(w, err.Error(), http.StatusConflict)
	case services.ErrSelfParent:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case services.ErrCycleDetected:
		h.sendError(w, err.Error(), http.StatusConflict)
	case services.ErrInvalidDepth:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case services.ErrInvalidDeleteMode:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case services.ErrReassignIDRequired:
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case services.ErrTargetNotFound:
		h.sendError(w, "Target department not found", http.StatusNotFound)
	default:
		h.logger.Error("Service error: %v", err)
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (h *DepartmentHandler) sendJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *DepartmentHandler) sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
