# ❓ Doubt 16: Top Go Interview Questions & Answers

A collection of the most frequently asked Go interview questions from Junior to Senior level.

---

## 1. Core Language & Memory

### Q1: What is the difference between `new()` and `make()`?
* **`new(T)`**: Allocates zeroed memory for type `T` and returns a **pointer `*T`**. Works for any type (e.g. `new(int)`).
* **`make(T, args)`**: Only used for slices, maps, and channels. It initializes the internal runtime structures and returns an initialized **value `T`**, not a pointer.

### Q2: What is Escape Analysis?
The Go compiler's static analysis to decide whether memory goes on the **Stack** or **Heap**.
* If a variable's lifetime is confined to the function, it stays on the **Stack** (fast, auto-reclaimed).
* If a pointer to the variable is returned or shared outside, it **"escapes to the heap"** (collected by GC).
* Checked via: `go build -gcflags="-m"`.

### Q3: How does slice capacity growth work?
A slice header has `[pointer, length, capacity]`. When `append()` exceeds capacity, Go allocates a new, larger backing array and copies elements over. Under 256 elements, it roughly doubles; for larger slices, it grows by ~1.25x.

---

## 2. Concurrency & Goroutines

### Q4: What is a Goroutine leak and how do you prevent it?
A Goroutine that remains blocked forever (waiting on a channel that is never sent to, or an infinite loop), consuming memory permanently.
* **Fix**: Always pass a `context.Context` with cancellation/timeout, or use buffered channels and timeouts via `select`.

### Q5: Buffered vs Unbuffered Channels?
* **Unbuffered (`make(chan int)`)**: Synchronous handoff. Sender blocks until receiver is ready, and receiver blocks until sender sends.
* **Buffered (`make(chan int, 5)`)**: Asynchronous up to capacity. Sender only blocks when the buffer is full.

### Q6: How does `select` work?
Allows a Goroutine to wait on multiple channel operations simultaneously.
* If multiple channels are ready, Go picks one at **random** (preventing starvation).
* If none are ready, the `default:` case runs without blocking.

---

## 3. Data Races & Architecture

### Q7: How do you detect Data Races?
Go has a built-in Race Detector. You run tests or builds with the `-race` flag:
```bash
go test -race ./...
```
It flags any unsynchronized concurrent read and write to the same memory address.

### Q8: What is the difference between `sync.Mutex` and `sync.RWMutex`?
* `sync.Mutex`: Exclusive access. Only 1 Goroutine can enter.
* `sync.RWMutex`: Shared read access. Multiple Goroutines can call `RLock()` simultaneously, but `Lock()` gives exclusive write access.
