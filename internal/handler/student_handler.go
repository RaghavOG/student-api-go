package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"student-api/internal/domain"
	"student-api/internal/dto"
	"student-api/internal/repository"
	"student-api/internal/service"
)

// StudentHandler handles HTTP requests for student operations.
type StudentHandler struct {
	service *service.StudentService
}

// NewStudentHandler creates a new StudentHandler instance.
func NewStudentHandler(svc *service.StudentService) *StudentHandler {
	return &StudentHandler{service: svc}
}

// RegisterRoutes registers all student CRUD routes onto an http.ServeMux.
func (h *StudentHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/students", h.Create)
	mux.HandleFunc("GET /api/v1/students", h.GetAll)
	mux.HandleFunc("GET /api/v1/students/{id}", h.GetByID)
	mux.HandleFunc("PUT /api/v1/students/{id}", h.Update)
	mux.HandleFunc("PATCH /api/v1/students/{id}", h.Patch)
	mux.HandleFunc("DELETE /api/v1/students/{id}", h.Delete)
}

// Create handles POST /api/v1/students.
func (h *StudentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateStudentRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	created, err := h.service.Create(r.Context(), req)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created, nil)
}

// GetByID handles GET /api/v1/students/{id}.
func (h *StudentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		WriteError(w, r, http.StatusBadRequest, "INVALID_ID", "student id parameter is required")
		return
	}

	student, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, student, nil)
}

// GetAll handles GET /api/v1/students.
func (h *StudentHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page := 1
	if pStr := q.Get("page"); pStr != "" {
		if p, err := strconv.Atoi(pStr); err == nil && p > 0 {
			page = p
		}
	}

	limit := 10
	if lStr := q.Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limit = l
		}
	}

	filter := repository.StudentFilter{
		Page:       page,
		Limit:      limit,
		Search:     q.Get("search"),
		Department: q.Get("department"),
		Status:     q.Get("status"),
		SortBy:     q.Get("sort_by"),
		SortOrder:  q.Get("sort_order"),
	}

	students, meta, err := h.service.GetAll(r.Context(), filter)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, students, meta)
}

// Update handles PUT /api/v1/students/{id} (full entity replacement).
func (h *StudentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		WriteError(w, r, http.StatusBadRequest, "INVALID_ID", "student id parameter is required")
		return
	}

	var req dto.UpdateStudentRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	updated, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated, nil)
}

// Patch handles PATCH /api/v1/students/{id} (partial entity modification).
func (h *StudentHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		WriteError(w, r, http.StatusBadRequest, "INVALID_ID", "student id parameter is required")
		return
	}

	var req dto.PatchStudentRequest
	if err := DecodeJSON(w, r, &req); err != nil {
		WriteError(w, r, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	patched, err := h.service.Patch(r.Context(), id, req)
	if err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	WriteJSON(w, http.StatusOK, patched, nil)
}

// Delete handles DELETE /api/v1/students/{id}.
func (h *StudentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		WriteError(w, r, http.StatusBadRequest, "INVALID_ID", "student id parameter is required")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *StudentHandler) handleServiceError(w http.ResponseWriter, r *http.Request, err error) {
	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		var details []ErrorDetail
		for field, msg := range valErr.Errors {
			details = append(details, ErrorDetail{Field: field, Message: msg})
		}
		WriteError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "Input validation failed", details...)
		return
	}

	switch {
	case errors.Is(err, domain.ErrNotFound):
		WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested student was not found")
	case errors.Is(err, domain.ErrConflict):
		WriteError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrInvalidInput):
		WriteError(w, r, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	default:
		WriteError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected internal server error occurred")
	}
}
