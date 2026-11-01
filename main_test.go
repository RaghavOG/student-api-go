package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"student-api/internal/config"
	"student-api/internal/dto"
	"student-api/internal/handler"
	"student-api/internal/middleware"
	"student-api/internal/repository"
	"student-api/internal/service"
)

func TestEndToEndLifecycle(t *testing.T) {
	cfg := config.Load()
	repo := repository.NewMemoryStudentRepository()
	svc := service.NewStudentService(repo, nil)

	mux := http.NewServeMux()
	handler.NewHealthHandler("1.0.0").RegisterRoutes(mux)
	handler.NewStudentHandler(svc).RegisterRoutes(mux)

	appHandler := middleware.Chain(
		mux,
		middleware.RequestID(),
		middleware.CORS(middleware.CORSConfig{
			AllowedOrigins: cfg.AllowedOrigins,
			AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Origin", "Content-Type", "Accept", "X-Request-ID"},
			MaxAge:         3600,
		}),
	)

	// Step 1: POST /api/v1/students
	createPayload := dto.CreateStudentRequest{
		FirstName:      "Alex",
		LastName:       "Turner",
		Email:          "alex.turner@arctic.io",
		Age:            21,
		Department:     "Musicology",
		GPA:            3.75,
		EnrollmentDate: "2023-09-15",
	}
	body, _ := json.Marshal(createPayload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	appHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	var res handler.StandardResponse
	_ = json.NewDecoder(rec.Body).Decode(&res)
	itemBytes, _ := json.Marshal(res.Data)
	var student map[string]any
	_ = json.Unmarshal(itemBytes, &student)
	studentID := student["id"].(string)

	// Step 2: GET /api/v1/students/{id}
	req = httptest.NewRequest(http.MethodGet, "/api/v1/students/"+studentID, nil)
	rec = httptest.NewRecorder()
	appHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	// Step 3: PATCH /api/v1/students/{id}
	newGPA := 3.95
	patchPayload := dto.PatchStudentRequest{GPA: &newGPA}
	patchBody, _ := json.Marshal(patchPayload)

	req = httptest.NewRequest(http.MethodPatch, "/api/v1/students/"+studentID, bytes.NewReader(patchBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	appHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on PATCH, got %d", rec.Code)
	}

	// Step 4: DELETE /api/v1/students/{id}
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/students/"+studentID, nil)
	rec = httptest.NewRecorder()
	appHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content on DELETE, got %d", rec.Code)
	}

	// Step 5: Verify GET /api/v1/students/{id} returns 404
	req = httptest.NewRequest(http.MethodGet, "/api/v1/students/"+studentID, nil)
	rec = httptest.NewRecorder()
	appHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found after deletion, got %d", rec.Code)
	}
}
