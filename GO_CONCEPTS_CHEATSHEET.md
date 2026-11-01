# 📘 Go Language Master Cheat Sheet: Core Concepts & Examples

This document provides simple definitions and clear code examples for every core topic in Go, following the standard Go roadmap.

---

## 1. Intro & Why Golang
* **What is Go?** An open-source, compiled, statically typed language created at Google by Robert Griesemer, Rob Pike, and Ken Thompson in 2009.
* **Why Golang?**
  - **Simplicity:** Only 25 keywords. Very little syntax sugar. Easy to learn and maintain.
  - **Speed:** Compiles directly to machine code (binary) with no JVM or interpreter overhead.
  - **Concurrency:** Built-in Goroutines (only ~2 KB memory per thread, vs ~1 MB in Java/OS threads).
  - **Single Static Binary:** Generates a standalone executable file with zero external dependencies.

---

## 2. Hello World Program
Every Go executable starts with `package main` and a `func main()`.

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

---

## 3. Simple Values & Data Types
Basic types in Go include strings, integers, floats, and booleans.

```go
func main() {
    var name string = "Alice"      // String
    var age int = 21               // Integer
    var gpa float64 = 3.85         // 64-bit Floating Point
    var isEnrolled bool = true     // Boolean
}
```

---

## 4. Variables
Go supports standard `var` declaration and short variable declaration `:=` (type is automatically inferred).

```go
// Method 1: Explicit type
var a int = 10

// Method 2: Inferred type
var b = "hello"

// Method 3: Short declaration (only inside functions)
c := 42
```

---

## 5. Constants & `iota`
Constants cannot be reassigned. `iota` is an auto-incrementing integer generator often used for enums.

```go
const Pi = 3.14159

// Using iota for auto-incrementing values (0, 1, 2)
const (
    StatusPending = iota // 0
    StatusActive         // 1
    StatusBlocked        // 2
)
```

---

## 6. Control Flow: If / Else
Go does not use parentheses around conditions. It also allows an **initialization statement** before the condition.

```go
// If with a short statement (scoped variable)
if score := 85; score >= 90 {
    fmt.Println("Grade A")
} else if score >= 80 {
    fmt.Println("Grade B")
} else {
    fmt.Println("Needs Improvement")
}
```

---

## 7. Control Flow: Switch
In Go, `break` is automatic (no accidental fallthrough like in C/Java).

```go
dept := "CS"

switch dept {
case "CS":
    fmt.Println("Computer Science")
case "EE", "ECE":
    fmt.Println("Electrical / Electronics")
default:
    fmt.Println("General Science")
}
```

---

## 8. For Loops (The Only Loop in Go)
Go has **only one looping keyword**: `for`. It replaces `while`, `do-while`, and standard loops.

```go
// 1. Standard 3-part loop
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// 2. While-style loop
n := 1
for n < 10 {
    n *= 2
}

// 3. Infinite loop (break to exit)
for {
    break
}
```

---

## 9. Arrays vs Slices

* **Array:** Fixed size (size is part of the type, e.g. `[3]int`).
* **Slice:** Dynamic, flexible view into an underlying array. **Used 99% of the time in Go.**

```go
// Array (fixed length 3)
var arr [3]string = [3]string{"a", "b", "c"}

// Slice (dynamic)
var s []string = []string{"a", "b"}

// Append to slice
s = append(s, "c", "d")

// Make slice with initial length and capacity
numbers := make([]int, 0, 10)
```

---

## 10. Maps (Hash Tables / Dictionaries)
Key-value storage. Unordered. Fast O(1) lookups.

```go
// Create map: key is string, value is float64
grades := make(map[string]float64)
grades["Alice"] = 3.9
grades["Bob"] = 3.5

// Safe check if a key exists using "comma ok" idiom
gpa, exists := grades["Charlie"]
if !exists {
    fmt.Println("Charlie not found")
}

// Delete key
delete(grades, "Bob")
```

---

## 11. Range (Looping over collections)
`range` iterates over slices, arrays, maps, or strings.

```go
students := []string{"Alice", "Bob", "Charlie"}

// Loop with index and value
for index, name := range students {
    fmt.Printf("Index: %d, Name: %s\n", index, name)
}

// Ignore index with blank identifier _
for _, name := range students {
    fmt.Println(name)
}
```

---

## 12. Functions & Multiple Return Values
Functions in Go can return **multiple values**, which is how errors are returned.

```go
// Returns result float64 and error
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("cannot divide by zero")
    }
    return a / b, nil
}
```

---

## 13. Variadic Functions
Functions that accept an arbitrary number of trailing arguments using `...`.

```go
func sum(numbers ...int) int {
    total := 0
    for _, n := range numbers {
        total += n
    }
    return total
}

// Call: sum(1, 2, 3, 4, 5)
```

---

## 14. Closures & Anonymous Functions
Functions can be stored in variables and retain access to variables from their outer scope.

```go
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

next := makeCounter()
fmt.Println(next()) // 1
fmt.Println(next()) // 2
```

---

## 15. Pointers
* `&` gets the memory address of a variable.
* `*` dereferences (reads or updates) the value stored at that address.

```go
x := 10
p := &x         // p holds memory address of x (type *int)

fmt.Println(*p) // 10 (reads value at address)

*p = 20         // changes x to 20
fmt.Println(x)  // 20
```

---

## 16. Structs & Methods
Go's alternative to classes. You attach methods via a **receiver**.

```go
type Student struct {
    Name string
    Age  int
}

// Method with pointer receiver (can modify the struct)
func (s *Student) HaveBirthday() {
    s.Age++
}
```

---

## 17. Interfaces (Implicit Implementation)
Go has **no `implements` keyword**. If a type defines all the methods in an interface, it automatically implements it!

```go
type Greeter interface {
    Greet() string
}

type Person struct {
    Name string
}

// Automatically implements Greeter
func (p Person) Greet() string {
    return "Hello, I am " + p.Name
}
```

---

## 18. Enums
Go creates enums by defining a custom type on top of `string` or `int`.

```go
type StudentStatus string

const (
    StatusActive    StudentStatus = "active"
    StatusInactive  StudentStatus = "inactive"
    StatusGraduated StudentStatus = "graduated"
)
```

---

## 19. Generics (Go 1.18+)
Allows writing functions and data structures that work across multiple types.

```go
// T can be any comparable type
func Contains[T comparable](slice []T, target T) bool {
    for _, item := range slice {
        if item == target {
            return true
        }
    }
    return false
}
```

---

## 20. Goroutines
Extremely lightweight concurrent functions managed by the Go runtime (starting at ~2 KB stack size, unlike ~1 MB OS threads).

```go
func printMessage(msg string) {
    fmt.Println(msg)
}

func main() {
    // Starts printMessage concurrently in the background!
    go printMessage("running in background goroutine")
}
```

---

## 21. WaitGroups (`sync.WaitGroup`)
Used to wait for a collection of goroutines to finish before exiting.

```go
import "sync"

func main() {
    var wg sync.WaitGroup

    for i := 1; i <= 3; i++ {
        wg.Add(1) // increment counter

        go func(id int) {
            defer wg.Done() // decrement counter when done
            fmt.Printf("Worker %d finished\n", id)
        }(i)
    }

    wg.Wait() // blocks until counter reaches 0
}
```

---

## 22. Channels
Pipelines used to safely communicate and synchronize data between goroutines without locks.

```go
func main() {
    ch := make(chan string) // create channel

    go func() {
        ch <- "data from worker" // send to channel
    }()

    msg := <-ch // receive from channel (blocks until data arrives)
    fmt.Println(msg)
}
```

---

## 23. Mutex (`sync.Mutex` & `sync.RWMutex`)
Prevents data races when multiple goroutines read or write to shared memory at the same time.

```go
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}
```

---

## 24. File Handling
Standard operations using the built-in `os` package.

```go
import "os"

// Writing to a file
err := os.WriteFile("notes.txt", []byte("Hello Go!"), 0644)

// Reading from a file
content, err := os.ReadFile("notes.txt")
```

---

## 25. Packages & Visibility Rules
* **Uppercase name = Public/Exported:** `Student`, `Create()` (can be used by other packages).
* **Lowercase name = Private/Unexported:** `student`, `calculate()` (only visible inside the same package).
