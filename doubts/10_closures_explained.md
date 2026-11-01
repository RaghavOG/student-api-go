# ❓ Doubt 10: What Are Closures in Go?

---

## 1. The Simple Definition

A **Closure** is an anonymous function (a function without a name) that **"captures" and remembers variables from outside its body**, even after the outer function has finished executing.

---

## 2. The Classic Counter Example

Look at this simple function that generates a counter:

```go
package main

import "fmt"

func makeCounter() func() int {
    count := 0 // Variable in outer function

    // Anonymous function that "closes over" the count variable
    return func() int {
        count++ // Remembers and modifies count!
        return count
    }
}

func main() {
    counterA := makeCounter()
    counterB := makeCounter()

    fmt.Println(counterA()) // 1
    fmt.Println(counterA()) // 2
    fmt.Println(counterA()) // 3

    fmt.Println(counterB()) // 1 (counterB has its own independent count!)
}
```

### Why is this special?
Usually, when `makeCounter()` finishes running, all its local variables (like `count`) are destroyed.
Because the returned function is a **closure**, Go keeps `count` alive in heap memory specifically for that function!

---

## 3. Real-World Use Cases in This Project

### Use Case 1: Writing HTTP Middlewares
Every single middleware in our project uses closures!
In [`internal/middleware/logger.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/middleware/logger.go):

```go
func Logger(logger *slog.Logger) Middleware {
    // The inner function captures 'logger' from the outer function!
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Can use 'logger' and 'next' here anytime!
            logger.Info("Request received")
            next.ServeHTTP(w, r)
        })
    }
}
```

---

### Use Case 2: Safely Passing Data to Goroutines
When starting a goroutine inside a loop, closures are used to avoid the classic race condition bug:

```go
for _, name := range []string{"Alice", "Bob", "Charlie"} {
    // Pass 'name' as a parameter so the closure captures a copy of each value:
    go func(n string) {
        fmt.Println("Processing student:", n)
    }(name)
}
```
