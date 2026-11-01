# 🎓 Student Management REST API (Go)

A clean, production-ready RESTful API built in Go for managing student records. Implements full CRUD operations (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`), robust input validation, thread-safe persistence, structured logging, middleware pipelines, and containerization.

---

## 🌟 Key Features

- **Standard Go Project Layout**: Clean, maintainable layered architecture (`cmd`, `internal`, `pkg`, `api`, `deployments`).
- **Full CRUD Support**:
  - `GET /api/v1/students` — Pagination, search, sorting, and department/status filtering.
  - `GET /api/v1/students/{id}` — Retrieve by unique identifier.
  - `POST /api/v1/students` — Create with strict payload validation and duplicate email prevention.
  - `PUT /api/v1/students/{id}` — Complete resource replacement (idempotent).
  - `PATCH /api/v1/students/{id}` — Partial field updates using pointer types.
  - `DELETE /api/v1/students/{id}` — Delete student record.
- **Production-Grade Resiliency**:
  - **Graceful Shutdown**: Traps `SIGINT`/`SIGTERM` to safely drain active connections within a configurable timeout.
  - **Structured Logging**: Built with Go's standard `log/slog` (JSON output in production, colorized text in development).
  - **Request ID Tracking**: Injects or propagates `X-Request-ID` across contexts and response headers.
  - **Panic Recovery Middleware**: Recovers from unhandled panics, logs stack traces, and returns HTTP 500 JSON.
  - **In-Memory Token Bucket Rate Limiter**: Per-client IP rate limiting with automated background eviction of idle clients.
  - **CORS Support**: Configurable allowed origins, headers, methods, and preflight handling.
  - **Liveness & Readiness Probes**: `/healthz` and `/readyz` for Kubernetes / container orchestration.
- **Docker & Compose Ready**: Multi-stage minimal Alpine image with non-root security privileges (`UID 10001`).

---

## 📁 Project Structure

```
├── api/
│   └── openapi.yaml                 # OpenAPI 3.0 (Swagger) Specification
├── cmd/
│   └── server/
│       └── main.go                  # Main executable entrypoint
├── deployments/
│   └── Dockerfile                   # Multi-stage production container build
├── internal/
│   ├── app/
│   │   └── app.go                   # Server bootstrap & lifecycle runner
│   ├── config/
│   │   └── config.go                # Environment variable configuration loader
│   ├── domain/
│   │   ├── student.go               # Student model and enum status definitions
│   │   └── errors.go                # Domain error definitions (ErrNotFound, ErrConflict)
│   ├── dto/
│   │   └── student_dto.go           # Request & Response structs and validators
│   ├── handler/
│   │   ├── student_handler.go       # HTTP REST endpoints (CRUD)
│   │   ├── health_handler.go        # Health & readiness probes (/healthz, /readyz)
│   │   └── response.go              # Standard JSON response & error formatting
│   ├── middleware/
│   │   ├── chain.go                 # Middleware chaining composer
│   │   ├── request_id.go            # Request ID context injector & header propagator
│   │   ├── logger.go                # Structured HTTP access logger (slog)
│   │   ├── recoverer.go             # Panic recovery with JSON error envelope
│   │   ├── cors.go                  # Cross-Origin Resource Sharing middleware
│   │   └── rate_limiter.go          # Token-bucket rate limiter per IP
│   ├── repository/
│   │   ├── repository.go            # StudentRepository interface & filter options
│   │   └── memory_repository.go     # Thread-safe in-memory store with indexing & search
│   ├── service/
│   │   └── student_service.go       # Business logic, email uniqueness checks, partial patch
│   └── validator/
│       └── validator.go             # Input validation helper (email, ranges, formats)
├── pkg/
│   └── idgen/
│       └── idgen.go                 # Cryptographically secure UUID v4 generator
├── scripts/
│   └── api-test.ps1                 # Automated PowerShell endpoint verification test
├── .dockerignore
├── .env.example                     # Sample environment configuration
├── .gitignore
├── docker-compose.yml               # Container orchestration
├── Dockerfile                       # Root Dockerfile
├── Makefile                         # Build and test shortcuts
├── go.mod
└── main.go                          # Root runner proxy
```

---

## 🚀 Getting Started

### Prerequisites

- **Go 1.22+** (tested on Go 1.22+)
- (Optional) **Docker** and **Docker Compose**

### Running Locally

```bash
# Clone or navigate to the repository
cd java-spring-learn

# Run directly from the root
go run .

# Or run via cmd/server
go run ./cmd/server
```

The server starts by default on port `8080`.

---

## 🧪 Running Tests

Execute all unit and integration tests across the codebase:

```bash
# Run all tests
go test -v ./...

# Run tests with race detection (if CGO is enabled)
go test -v -race ./...

# Run tests with coverage output
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

---

## 📡 API Reference & Examples

### 1. Health Checks

#### Liveness Probe
```bash
curl -X GET http://localhost:8080/healthz
```
*Response (`200 OK`):*
```json
{
  "success": true,
  "data": {
    "status": "UP",
    "uptime": "2m34s",
    "version": "1.0.0",
    "timestamp": "2026-11-01T22:00:00Z"
  }
}
```

---

### 2. Student CRUD Operations

#### A. List Students (`GET /api/v1/students`)

Supports pagination (`page`, `limit`), department filter (`department`), status filter (`status`), search query (`search`), and sorting (`sort_by`, `sort_order`).

```bash
# List first page
curl -X GET "http://localhost:8080/api/v1/students?page=1&limit=5"

# Search by keyword and filter by department
curl -X GET "http://localhost:8080/api/v1/students?search=alice&department=Computer%20Science"

# Sort by GPA descending
curl -X GET "http://localhost:8080/api/v1/students?sort_by=gpa&sort_order=desc"
```

*Response (`200 OK`):*
```json
{
  "success": true,
  "data": [
    {
      "id": "e3025eb7-b769-42b7-8ceb-be13303c734b",
      "first_name": "Alice",
      "last_name": "Johnson",
      "email": "alice.johnson@university.edu",
      "age": 20,
      "department": "Computer Science",
      "gpa": 3.92,
      "status": "active",
      "enrollment_date": "2023-09-01",
      "created_at": "2026-04-15T22:00:00Z",
      "updated_at": "2026-10-22T22:00:00Z"
    }
  ],
  "meta": {
    "current_page": 1,
    "limit": 5,
    "total_items": 5,
    "total_pages": 1,
    "has_next": false,
    "has_previous": false
  }
}
```

---

#### B. Get Student by ID (`GET /api/v1/students/{id}`)

```bash
curl -X GET http://localhost:8080/api/v1/students/e3025eb7-b769-42b7-8ceb-be13303c734b
```

---

#### C. Create Student (`POST /api/v1/students`)

```bash
curl -X POST http://localhost:8080/api/v1/students \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Grace",
    "last_name": "Hopper",
    "email": "grace.hopper@navy.mil",
    "age": 28,
    "department": "Computer Science",
    "gpa": 4.0,
    "status": "active",
    "enrollment_date": "2024-01-15"
  }'
```

*Response (`201 Created`):*
```json
{
  "success": true,
  "data": {
    "id": "7bf3cd82-41ba-4340-9a3c-b1cb3b320d58",
    "first_name": "Grace",
    "last_name": "Hopper",
    "email": "grace.hopper@navy.mil",
    "age": 28,
    "department": "Computer Science",
    "gpa": 4.0,
    "status": "active",
    "enrollment_date": "2024-01-15",
    "created_at": "2026-11-01T22:05:00Z",
    "updated_at": "2026-11-01T22:05:00Z"
  }
}
```

---

#### D. Full Update / Replace (`PUT /api/v1/students/{id}`)

Replaces all fields on the student record (idempotent):

```bash
curl -X PUT http://localhost:8080/api/v1/students/7bf3cd82-41ba-4340-9a3c-b1cb3b320d58 \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Grace",
    "last_name": "Hopper-Brewster",
    "email": "grace.hopper@navy.mil",
    "age": 29,
    "department": "Advanced Computing",
    "gpa": 4.0,
    "status": "active",
    "enrollment_date": "2024-01-15"
  }'
```

---

#### E. Partial Update (`PATCH /api/v1/students/{id}`)

Modifies only the fields included in the request body:

```bash
curl -X PATCH http://localhost:8080/api/v1/students/7bf3cd82-41ba-4340-9a3c-b1cb3b320d58 \
  -H "Content-Type: application/json" \
  -d '{
    "gpa": 3.98,
    "status": "graduated"
  }'
```

---

#### F. Delete Student (`DELETE /api/v1/students/{id}`)

```bash
curl -X DELETE http://localhost:8080/api/v1/students/7bf3cd82-41ba-4340-9a3c-b1cb3b320d58
```
*Response (`204 No Content`)*

---

## ⚠️ Error Envelope Format

All errors return a consistent, parseable JSON payload:

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Input validation failed",
    "details": [
      {
        "field": "email",
        "message": "must be a valid email address"
      },
      {
        "field": "gpa",
        "message": "value must be between 0.0 and 4.0"
      }
    ]
  },
  "request_id": "7c13a299-e653-4851-9ef2-5b92787eeb4c"
}
```

---

## ⚙️ Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Port for the HTTP server |
| `APP_ENV` | `development` | Environment mode (`development` or `production`) |
| `READ_TIMEOUT_SECONDS` | `10` | Maximum duration for reading request headers & body |
| `WRITE_TIMEOUT_SECONDS` | `15` | Maximum duration before timing out response writes |
| `IDLE_TIMEOUT_SECONDS` | `60` | Maximum time to keep idle keep-alive connections |
| `SHUTDOWN_TIMEOUT_SECONDS` | `10` | Timeout window for draining active connections during shutdown |
| `RATE_LIMIT_RPS` | `50.0` | In-memory token bucket replenishment rate (requests/sec) |
| `RATE_LIMIT_BURST` | `100` | In-memory token bucket burst limit |
| `CORS_ALLOWED_ORIGINS` | `*` | Comma-delimited list of permitted CORS origins |
| `SEED_DEMO_DATA` | `true` | Populate initial realistic student records on startup |

---

## 🐳 Docker & Docker Compose Deployment

### Multi-stage Docker Build

```bash
# Build the production image
docker build -t student-api:latest .

# Run containerized service
docker run -p 8080:8080 --rm --name student-api-service student-api:latest
```

### Docker Compose

```bash
# Start service in the background
docker compose up -d

# Check service logs
docker compose logs -f

# Stop service
docker compose down
```
