# ❓ Doubt 02: Adding a GET API at the Root `/` Endpoint

---

## 1. The Core Routing Rule in Go 1.22+

In Go's standard router (`http.ServeMux`), paths ending with a slash act as a **prefix wildcard**:
* `GET /` matches `/`, `/about`, `/users/123`, and everything else that has no other specific route.
* `GET /{$}` tells Go to match **strictly the exact end of the path `/`**.

```go
// Matches ONLY GET http://localhost:8080/
mux.HandleFunc("GET /{$}", h.Root)

// Matches GET http://localhost:8080/healthz
mux.HandleFunc("GET /healthz", h.Liveness)
```

---

## 2. Complete Code Example

### A. Define the Handler Function:
```go
func (h *HealthHandler) Root(w http.ResponseWriter, r *http.Request) {
    WriteJSON(w, http.StatusOK, map[string]any{
        "name":      "Student Management API",
        "version":   "1.0.0",
        "status":    "running",
        "endpoints": map[string]string{
            "health":   "/healthz",
            "ready":    "/readyz",
            "students": "/api/v1/students",
        },
    }, nil)
}
```

### B. Register the Route:
```go
func (h *HealthHandler) RegisterRoutes(mux *http.ServeMux) {
    mux.HandleFunc("GET /{$}", h.Root) // Exact root match
    mux.HandleFunc("GET /healthz", h.Liveness)
    mux.HandleFunc("GET /readyz", h.Readiness)
}
```

---

## 3. How to Test
```bash
curl http://localhost:8080/
```
Output:
```json
{
  "success": true,
  "data": {
    "name": "Student Management API",
    "status": "running",
    "version": "1.0.0"
  }
}
```
