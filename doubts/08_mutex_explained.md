# ❓ Doubt 08: What Is a Mutex? (`sync.Mutex` & `sync.RWMutex`)

---

## 1. The Real-World Analogy: The Single-Key Restroom

Imagine a busy coffee shop with **one single restroom**:
* When a customer enters, they take the **key** and **lock** the door from the inside.
* If 5 other people arrive, they must wait patiently outside in line.
* When the customer finishes, they unlock the door and hand the key to the next person.

**Mutex** stands for **Mut**ual **Ex**clusion. It ensures that only **one goroutine at a time** can read or write to shared memory.

---

## 2. Why Do We Need a Mutex in Go?

In Go, maps and slices are **not thread-safe**.
If two users call your API at the exact same millisecond:
* User 1 tries to write `students["123"] = studentA`
* User 2 tries to write `students["456"] = studentB`

Without a mutex, Go will immediately crash with a fatal runtime error:
```
fatal error: concurrent map writes
```

---

## 3. How to Use a Mutex in Go

```go
package main

import (
    "fmt"
    "sync"
)

type SafeCounter struct {
    mu    sync.Mutex // The lock
    count int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()         // 1. Take the key (lock the door)
    defer c.mu.Unlock() // 2. Always release the key when done!

    c.count++ // 3. Safe to modify! No other goroutine can touch this now.
}
```

---

## 4. `sync.Mutex` vs `sync.RWMutex` (Read-Write Mutex)

In our project [`internal/repository/memory_repository.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/repository/memory_repository.go), we used `sync.RWMutex`:

* **`sync.Mutex`**: Only 1 person can enter, period (even if they just want to look/read).
* **`sync.RWMutex`**:
  * **Multiple readers can read at the same time** (`r.mu.RLock()` / `r.mu.RUnlock()`). Reading doesn't corrupt data!
  * **Only ONE writer can write** (`r.mu.Lock()` / `r.mu.Unlock()`). Writing requires exclusive lock (all readers and other writers wait).

### Example from our Repository:
```go
// 1. Reading (Fast! 100 people can read at the same millisecond):
func (r *MemoryStudentRepository) GetByID(ctx context.Context, id string) (*domain.Student, error) {
    r.mu.RLock()         // Read Lock
    defer r.mu.RUnlock()
    return r.students[id], nil
}

// 2. Writing (Exclusive! Only 1 person can create at a time):
func (r *MemoryStudentRepository) Create(ctx context.Context, s *domain.Student) error {
    r.mu.Lock()         // Exclusive Write Lock
    defer r.mu.Unlock()
    r.students[s.ID] = s
    return nil
}
```
