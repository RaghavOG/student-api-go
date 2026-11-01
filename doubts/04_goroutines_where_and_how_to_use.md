# ❓ Doubt 04: Where and How to Use Goroutines in a Backend API

---

## 1. What Is a Goroutine?
A **goroutine** is a lightweight thread managed by the Go runtime, not the operating system.
* OS Thread (Java/C++): ~1 MB stack size, heavy to switch between threads.
* Goroutine (Go): **~2 KB stack size**. You can run **hundreds of thousands** concurrently without running out of RAM.

You start a goroutine by putting the word `go` in front of any function call:
```go
go doSomethingInBackground()
```

---

## 2. Where Are Goroutines Already Running in This Project?

1. **Every HTTP Request**:
   Go's built-in `net/http` automatically launches a separate goroutine for every single incoming HTTP request. You get concurrent request handling for free!

2. **In-Memory Rate Limiter Cleanup**:
   In [`internal/middleware/rate_limiter.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/middleware/rate_limiter.go):
   ```go
   // Runs an independent background loop that wakes up every 2 minutes to evict stale IPs
   go rl.cleanupLoop()
   ```

3. **Graceful Server Shutdown**:
   In [`internal/app/app.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/app/app.go):
   ```go
   // Starts the server concurrently so main thread can wait for Ctrl+C to shut down
   go func() {
       server.ListenAndServe()
   }()
   ```

---

## 3. Real-World Use Cases in a Backend API

### Pattern 1: "Fire-and-Forget" (Async Email / Audit Logging)
When a user registers, sending an email via SMTP might take 500ms. If you do it synchronously, the user waits.
With a goroutine, you send the email in the background and respond in 2ms:

```go
func (s *StudentService) Create(ctx context.Context, req dto.CreateStudentRequest) (*domain.Student, error) {
    // 1. Save student to database
    student := ...
    s.repo.Create(ctx, student)

    // 2. Fire and Forget in a Goroutine!
    go func(email, name string) {
        // This runs in the background. Does NOT block the HTTP response!
        err := sendWelcomeEmail(email, name)
        if err != nil {
            log.Printf("Failed to send welcome email to %s: %v", email, err)
        }
    }(student.Email, student.FirstName)

    // 3. Return 201 Created immediately
    return student, nil
}
```

---

### Pattern 2: Parallel Fan-Out (Fetching from Multiple Sources)
Suppose you need to fetch data from 3 separate external services:
* Sequential: `100ms + 100ms + 100ms = 300ms total`
* With Goroutines: **All 3 run at the exact same time = 100ms total!**

```go
func getStudentDashboard(studentID string) {
    var wg sync.WaitGroup
    wg.Add(3) // We have 3 parallel tasks

    go func() {
        defer wg.Done()
        fetchLibraryBooks(studentID)
    }()

    go func() {
        defer wg.Done()
        fetchExamGrades(studentID)
    }()

    go func() {
        defer wg.Done()
        fetchFeeStatus(studentID)
    }()

    wg.Wait() // Wait until all 3 goroutines finish
}
```
