# ❓ Doubt 07: What Does `defer` Mean? And What Are `*` and `&`?

---

## 1. You Are 100% Right About Pointers!

Your intuition is spot on:
* **`&` (Address-Of Operator):** Gives you the **memory address** of where a variable lives.
* **`*` (Dereference Operator / Pointer Type):** Reads or changes the **value stored at that memory address**.

Just like in C/C++, but with two huge upgrades in Go:
1. **No manual `free()` / `delete`**: Go has an automatic Garbage Collector, so you never get memory leaks from forgetting to free memory.
2. **No dangerous pointer arithmetic**: You cannot do `p++` into random memory, preventing segmentation faults and buffer overflow security bugs.

---

### Visualizing `&` and `*` in Go

```go
package main

import "fmt"

func main() {
    age := 20

    // &age gives the memory address (e.g., 0xc000018030)
    var ptr *int = &age

    fmt.Println("Value of age:", age)       // 20
    fmt.Println("Memory address:", ptr)     // 0xc000018030
    fmt.Println("Value at address:", *ptr)  // 20

    // Modifying value through pointer
    *ptr = 25
    fmt.Println("New value of age:", age)   // 25 (original changed!)
}
```

---

### The 3 Reasons We Use Pointers in Go:

#### 1. Mutating Structs in Methods (Receiver)
Without a pointer `*`, Go passes a **copy** of the struct, so changes are lost:
```go
// WON'T work: s is just a copy!
func (s Student) ChangeName(newName string) {
    s.FirstName = newName // Changes copy, original student remains unchanged!
}

// WORKS: *Student points to the original memory!
func (s *Student) ChangeName(newName string) {
    s.FirstName = newName // Changes original student!
}
```

#### 2. Efficiency (Zero Copying)
If a struct has 50 fields, passing it by value copies all 50 fields into memory on every function call. Passing `*Student` only copies a tiny 8-byte pointer address.

#### 3. Optional Fields in `PATCH` APIs (`nil` vs empty)
In our [`internal/dto/student_dto.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/dto/student_dto.go):
```go
type PatchStudentRequest struct {
    FirstName *string  `json:"first_name"`
    GPA       *float64 `json:"gpa"`
}
```
* A normal `string` defaults to `""` (empty string). You cannot tell if the user sent `""` or sent nothing at all.
* A pointer `*string` defaults to **`nil`**.
  - `FirstName == nil` $\rightarrow$ User didn't include it in JSON. Don't touch it!
  - `FirstName != nil` $\rightarrow$ User provided a new value: update it to `*FirstName`!

---

## 2. What Does `defer` Mean?

`defer` tells Go: **"Wait! Do NOT run this statement right now. Run it at the very end when this entire function is finishing."**

It runs right before the function exits — **even if there is an early `return` or a `panic`!**

---

### A Simple Example:
```go
package main

import "fmt"

func example() {
    defer fmt.Println("3. World (deferred)") // Runs LAST!

    fmt.Println("1. Hello")
    fmt.Println("2. Middle")
}
```
**Output:**
```
1. Hello
2. Middle
3. World (deferred)
```

---

### Real-World Use Cases for `defer`:

#### Use Case 1: Unlocking Mutexes (Preventing Deadlocks)
In our repository [`internal/repository/memory_repository.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/repository/memory_repository.go):
```go
func (r *MemoryStudentRepository) Create(ctx context.Context, s *domain.Student) error {
    r.mu.Lock()
    defer r.mu.Unlock() // Guarantees the lock is ALWAYS released when function returns!

    if exists {
        return domain.ErrConflict // Mutex automatically unlocks here!
    }

    r.students[s.ID] = s
    return nil // Mutex automatically unlocks here too!
}
```
Without `defer`, if you returned early on line 5, you would forget to unlock, and the entire server would freeze in a permanent **deadlock**!

---

#### Use Case 2: Closing Files and Database Connections
```go
file, err := os.Open("data.txt")
if err != nil {
    return err
}
defer file.Close() // File is guaranteed to close when function ends

// Read file, do complex processing...
// You never have to worry about forgetting file.Close() at the end!
```

---

#### Use Case 3: LIFO Order (Last-In, First-Out)
If you have multiple `defer` calls, they run in reverse order (like a stack):
```go
func main() {
    defer fmt.Println("1st defer")
    defer fmt.Println("2nd defer")
    defer fmt.Println("3rd defer")
}
```
**Output:**
```
3rd defer
2nd defer
1st defer
```
