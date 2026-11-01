# 📚 Go Packages & Beginner's Mental Model Guide

This guide explains **every package** used in this project, **why** it is used, and gives you a **simple mental model** so you can easily remember how Go code works!

---

## 🍽️ The Restaurant Analogy (How Everything Connects)

If you have ever ordered food at a restaurant, you already understand this architecture:

```
[Customer (Browser/Postman)]
             │
             ▼
    [1. Middleware]      --> The Security Guard (checks rate limit, logs arrival)
             │
             ▼
    [2. Handler]         --> The Waiter (takes your JSON order, brings back JSON food)
             │
             ▼
    [3. Validator]       --> The Order Checker (did you forget required fields?)
             │
             ▼
    [4. Service]         --> The Chef (the business brain: checks rules, creates ID)
             │
             ▼
    [5. Repository]      --> The Refrigerator/Pantry (where data is stored & fetched)
             │
             ▼
    [6. Domain Model]    --> The Recipe (defines what a "Student" looks like)
```

---



## 📦 1. Go Standard Library Packages (Built-in to Go)

Go is famous for having "batteries included" — you do not need 50 external npm or Maven packages to build a production server.


| Package                | What it does                   | Real-World Purpose in this Project                                                                                                                 |
| ---------------------- | ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `net/http`             | The web server & router        | Listens on port 8080, routes URLs like `POST /api/v1/students`, and reads/writes HTTP requests & responses.                                        |
| `encoding/json`        | JSON serializer / deserializer | Converts Go structs into JSON text (`Encode`), and incoming JSON text into Go structs (`Decode`).                                                  |
| `log/slog`             | Structured logger              | Modern logging built into Go. Prints clean, timestamped key-value logs (like `msg="student created" id=123`).                                      |
| `sync`                 | Thread-safe locks              | When 100 users hit your API at the exact same millisecond, `sync.RWMutex` prevents two requests from corrupting the student list at the same time. |
| `context`              | Request lifecycle carrier      | Passes request cancellation, timeouts, and request IDs through every layer of the app.                                                             |
| `crypto/rand`          | Secure random numbers          | Generates cryptographically unpredictable random bytes for generating student UUIDs.                                                               |
| `time`                 | Clock & timestamps             | Tracks `created_at`, `updated_at`, server uptime, and connection timeouts.                                                                         |
| `strings`              | Text manipulation              | Cleans user input: trims whitespace (`TrimSpace`), converts emails to lowercase (`ToLower`).                                                       |
| `regexp`               | Regular expressions            | Verifies that emails look like `name@domain.com`.                                                                                                  |
| `os` **&** `os/signal` | OS interaction & signals       | Reads environment variables (`os.Getenv`) and listens for Ctrl+C (`SIGINT`) so the server shuts down cleanly.                                      |
| `syscall`              | Low-level OS signals           | Catches container termination signals (`SIGTERM`) when Docker or Kubernetes stops the app.                                                         |
| `strconv`              | String conversion              | Converts query parameters like `?page=2` from string `"2"` to integer `2`.                                                                         |
| `math`                 | Math operations                | Calculates total pages (`math.Ceil(total / limit)`).                                                                                               |
| `fmt`                  | Formatted I/O                  | Builds strings and error messages (`fmt.Sprintf`, `fmt.Errorf`).                                                                                   |
| `errors`               | Error handling                 | Creates and inspects errors (`errors.New`, `errors.Is`, `errors.As`).                                                                              |


---



## 🏗️ 2. Internal Packages (Our Code Folders)

Inside the `internal/` folder, code is organized by responsibility:

### 1. `internal/domain` (The Core Entities)

- **File:** `student.go`, `errors.go`
- **What it is:** The pure data model.
- **Why it exists:** Defines what a `Student` is (`ID`, `FirstName`, `Email`, `GPA`, `Status`). It doesn't care about HTTP, databases, or JSON — it's the heart of the business.



### 2. `internal/dto` (Data Transfer Objects)

- **File:** `student_dto.go`
- **What it is:** The format of data entering or leaving the API.
- **Why it exists:** What a user sends on `POST` is different from what's in the database (e.g., user doesn't send `ID` or `CreatedAt` — the server generates those!). `PatchStudentRequest` uses pointers (`*string`) so we can tell if a field was sent or left blank.



### 3. `internal/validator` (The Guard)

- **File:** `validator.go`
- **What it is:** Simple rules engine.
- **Why it exists:** Checks if email is valid, GPA is between 0.0 and 4.0, age is between 16 and 100, and required fields are not blank.



### 4. `internal/repository` (The Storage)

- **File:** `repository.go`, `memory_repository.go`
- **What it is:** The storage vault.
- **Why it exists:** Defines an interface (`StudentRepository`) with `Create`, `GetByID`, `GetAll`, `Update`, `Delete`. If tomorrow you want to switch from In-Memory to PostgreSQL or MongoDB, you only rewrite this package — the rest of the app doesn't change!



### 5. `internal/service` (The Brain)

- **File:** `student_service.go`
- **What it is:** Business logic.
- **Why it exists:** Coordinates the flow:
  1. Runs validation.
  2. Checks if email is already taken.
  3. Generates a new UUID.
  4. Calls repository to save.



### 6. `internal/handler` (The HTTP Receptionist)

- **File:** `student_handler.go`, `health_handler.go`, `response.go`
- **What it is:** Web layer.
- **Why it exists:** Reads the HTTP request body, calls the Service, and formats the result as a nice JSON response (`200 OK`, `201 Created`, `404 Not Found`).



### 7. `internal/middleware` (The Security Checkpoints)

- **File:** `logger.go`, `cors.go`, `rate_limiter.go`, `recoverer.go`, `request_id.go`
- **What it is:** Functions that run *before* and *after* every single request.
- **Why it exists:**
  - **Logger:** Prints `method=GET path=/api/v1/students duration=2ms`.
  - **Recoverer:** If code panics (crashes), it catches it so the whole server doesn't die!
  - **Rate Limiter:** Stops bots from spamming 1,000 requests per second.
  - **CORS:** Allows frontend apps (React, Vue, mobile) to make requests.
  - **Request ID:** Gives every request a tracking code (like a package tracking number).



### 8. `pkg/idgen` (Helper Tool)

- **File:** `idgen.go`
- **What it is:** A utility to make UUIDs like `f47ac10b-58cc-4372-a567-0e02b2c3d479`.

---



