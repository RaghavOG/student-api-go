package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"student-api/internal/domain"
	"student-api/internal/dto"
	"student-api/internal/handler"
	"student-api/internal/middleware"
	"student-api/internal/repository"
	"student-api/internal/service"
)

type testServer struct {
	handler http.Handler
	repo    *repository.MemoryStudentRepository
	svc     *service.StudentService
}

func setupTestServer() *testServer {
	repo := repository.NewMemoryStudentRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := service.NewStudentService(repo, logger)

	mux := http.NewServeMux()
	health := handler.NewHealthHandler("1.0.0-test")
	health.RegisterRoutes(mux)

	studentH := handler.NewStudentHandler(svc)
	studentH.RegisterRoutes(mux)

	wrapped := middleware.Chain(
		mux,
		middleware.RequestID(),
		middleware.Recoverer(logger),
		middleware.CORS(middleware.DefaultCORSConfig()),
	)

	return &testServer{
		handler: wrapped,
		repo:    repo,
		svc:     svc,
	}
}

func TestHealthEndpoints(t *testing.T) {
	ts := setupTestServer()

	// Test GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from GET /, got %d", rec.Code)
	}

	var rootBody map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&rootBody)
	if rootBody["success"] != true {
		t.Errorf("expected success true for root endpoint, got %v", rootBody["success"])
	}

	// Test /healthz
	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec = httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /healthz, got %d", rec.Code)
	}

	var body map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if body["success"] != true {
		t.Errorf("expected success true, got %v", body["success"])
	}

	// Test /readyz
	req = httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec = httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from /readyz, got %d", rec.Code)
	}
}

func TestStudentHandler_Create_Success(t *testing.T) {
	ts := setupTestServer()

	payload := dto.CreateStudentRequest{
		FirstName:      "Maria",
		LastName:       "Garcia",
		Email:          "maria.garcia@example.com",
		Age:            21,
		Department:     "Bioengineering",
		GPA:            3.95,
		EnrollmentDate: "2023-09-01",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var res handler.StandardResponse
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !res.Success {
		t.Fatal("expected success=true")
	}

	dataBytes, _ := json.Marshal(res.Data)
	var student domain.Student
	_ = json.Unmarshal(dataBytes, &student)

	if student.ID == "" {
		t.Error("expected non-empty student ID")
	}
	if student.Email != "maria.garcia@example.com" {
		t.Errorf("expected email maria.garcia@example.com, got %s", student.Email)
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("expected X-Request-ID response header to be set")
	}
}

func TestStudentHandler_Create_ValidationFailure(t *testing.T) {
	ts := setupTestServer()

	// Invalid payload: bad email, out-of-range GPA, missing department
	payload := map[string]any{
		"first_name": "Maria",
		"last_name":  "Garcia",
		"email":      "not-an-email",
		"age":        12, // too young
		"gpa":        4.5,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/students", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 Unprocessable Entity, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var errRes handler.ErrorResponse
	_ = json.NewDecoder(rec.Body).Decode(&errRes)

	if errRes.Error.Code != "VALIDATION_FAILED" {
		t.Errorf("expected code VALIDATION_FAILED, got %s", errRes.Error.Code)
	}
	if len(errRes.Error.Details) == 0 {
		t.Error("expected validation error details")
	}
}

func TestStudentHandler_Create_DuplicateEmailConflict(t *testing.T) {
	ts := setupTestServer()

	payload := dto.CreateStudentRequest{
		FirstName:      "Maria",
		LastName:       "Garcia",
		Email:          "maria.garcia@example.com",
		Age:            21,
		Department:     "Bioengineering",
		GPA:            3.95,
		EnrollmentDate: "2023-09-01",
	}
	body, _ := json.Marshal(payload)

	// First creation
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/students", bytes.NewReader(body))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("expected 201 on first creation, got %d", rec1.Code)
	}

	// Second creation with same email
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/students", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate email, got %d", rec2.Code)
	}
}

func TestStudentHandler_GetByID(t *testing.T) {
	ts := setupTestServer()

	// Seed one student
	created, _ := ts.svc.Create(context.Background(), dto.CreateStudentRequest{
		FirstName:      "Lucas",
		LastName:       "Scott",
		Email:          "lucas@example.com",
		Age:            22,
		Department:     "Literature",
		GPA:            3.6,
		EnrollmentDate: "2022-09-01",
	})

	// 1. Success
	req := httptest.NewRequest(http.MethodGet, "/api/v1/students/"+created.ID, nil)
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	// 2. Not Found
	req404 := httptest.NewRequest(http.MethodGet, "/api/v1/students/non-existent-id", nil)
	rec404 := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec404, req404)

	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found, got %d", rec404.Code)
	}
}

func TestStudentHandler_GetAll_FilteringAndPagination(t *testing.T) {
	ts := setupTestServer()

	ts.repo.Seed(
		domain.Student{ID: "s1", FirstName: "David", LastName: "Miller", Email: "david@example.com", Department: "Physics", Status: domain.StatusActive, GPA: 3.8, Age: 20},
		domain.Student{ID: "s2", FirstName: "Diana", LastName: "Prince", Email: "diana@example.com", Department: "Physics", Status: domain.StatusActive, GPA: 3.9, Age: 21},
		domain.Student{ID: "s3", FirstName: "Bruce", LastName: "Wayne", Email: "bruce@example.com", Department: "Business", Status: domain.StatusGraduated, GPA: 3.5, Age: 24},
	)

	// Filter by Department=Physics
	req := httptest.NewRequest(http.MethodGet, "/api/v1/students?department=Physics", nil)
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var res handler.StandardResponse
	_ = json.NewDecoder(rec.Body).Decode(&res)

	dataList, ok := res.Data.([]any)
	if !ok || len(dataList) != 2 {
		t.Fatalf("expected 2 physics students, got %v", res.Data)
	}

	// Pagination limit=1
	req = httptest.NewRequest(http.MethodGet, "/api/v1/students?page=1&limit=1", nil)
	rec = httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	var pageRes handler.StandardResponse
	_ = json.NewDecoder(rec.Body).Decode(&pageRes)

	dataList = pageRes.Data.([]any)
	if len(dataList) != 1 {
		t.Fatalf("expected 1 student on page 1, got %d", len(dataList))
	}
}

func TestStudentHandler_Update_PUT(t *testing.T) {
	ts := setupTestServer()

	created, _ := ts.svc.Create(context.Background(), dto.CreateStudentRequest{
		FirstName:      "Peter",
		LastName:       "Parker",
		Email:          "peter.parker@example.com",
		Age:            20,
		Department:     "Journalism",
		GPA:            3.8,
		EnrollmentDate: "2023-09-01",
	})

	updateBody := dto.UpdateStudentRequest{
		FirstName:      "Peter",
		LastName:       "Parker",
		Email:          "spidey@example.com",
		Age:            21,
		Department:     "Biochemistry",
		GPA:            3.95,
		Status:         "active",
		EnrollmentDate: "2023-09-01",
	}
	raw, _ := json.Marshal(updateBody)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/students/"+created.ID, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on PUT, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var res handler.StandardResponse
	_ = json.NewDecoder(rec.Body).Decode(&res)
	itemBytes, _ := json.Marshal(res.Data)
	var updated domain.Student
	_ = json.Unmarshal(itemBytes, &updated)

	if updated.Email != "spidey@example.com" || updated.Department != "Biochemistry" || updated.GPA != 3.95 {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}
}

func TestStudentHandler_Patch_PATCH(t *testing.T) {
	ts := setupTestServer()

	created, _ := ts.svc.Create(context.Background(), dto.CreateStudentRequest{
		FirstName:      "Barry",
		LastName:       "Allen",
		Email:          "barry.allen@example.com",
		Age:            22,
		Department:     "Forensics",
		GPA:            3.7,
		EnrollmentDate: "2022-09-01",
	})

	// Patch only GPA
	newGPA := 3.98
	patchBody := dto.PatchStudentRequest{
		GPA: &newGPA,
	}
	raw, _ := json.Marshal(patchBody)

	req := httptest.NewRequest(http.MethodPatch, "/api/v1/students/"+created.ID, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on PATCH, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var res handler.StandardResponse
	_ = json.NewDecoder(rec.Body).Decode(&res)
	itemBytes, _ := json.Marshal(res.Data)
	var patched domain.Student
	_ = json.Unmarshal(itemBytes, &patched)

	if patched.GPA != 3.98 {
		t.Errorf("expected patched GPA 3.98, got %.2f", patched.GPA)
	}
	if patched.FirstName != "Barry" || patched.Department != "Forensics" {
		t.Errorf("expected untouched fields to remain identical: %+v", patched)
	}
}

func TestStudentHandler_Delete(t *testing.T) {
	ts := setupTestServer()

	created, _ := ts.svc.Create(context.Background(), dto.CreateStudentRequest{
		FirstName:      "Clark",
		LastName:       "Kent",
		Email:          "clark.kent@example.com",
		Age:            23,
		Department:     "Journalism",
		GPA:            3.9,
		EnrollmentDate: "2021-09-01",
	})

	// DELETE
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/students/"+created.ID, nil)
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content on DELETE, got %d", rec.Code)
	}

	// Subsequent GET should return 404
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/students/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	ts.handler.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found after deletion, got %d", getRec.Code)
	}
}

func TestCORS_Preflight(t *testing.T) {
	ts := setupTestServer()

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/students", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content on OPTIONS, got %d", rec.Code)
	}

	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("expected Access-Control-Allow-Origin header to be present")
	}
}
