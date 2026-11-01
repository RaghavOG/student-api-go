# ❓ Doubt 15: What Is the M:N Scheduler Model in Go?

---

## 1. The 3 Concurrency Models in Programming

| Model | Languages | How it works | Pros & Cons |
|---|---|---|---|
| **1:1** | Traditional Java, C++ | 1 language thread = 1 OS Kernel thread | Parallel on multi-core, but heavy (~1MB stack), slow context switches. |
| **1:N** | Node.js, Python asyncio | Many tasks = 1 single OS thread | Lightweight, but cannot use multiple CPU cores without clustering. |
| **M:N** | **Go (Goroutines)** | **M** Goroutines mapped onto **N** OS threads | **Best of both worlds:** Lightweight (~2KB), multi-core parallel, user-space scheduling! |

---

## 2. The GMP Model (The Interview Core)

Go's scheduler is built on three entities: **G**, **M**, and **P**:

* **G (Goroutine):**
  Represents a lightweight Go thread. Contains its own 2KB stack, instruction pointer, and scheduling state.
* **M (Machine):**
  An actual Operating System thread managed by the OS kernel.
* **P (Processor):**
  A logical resource representing a context to execute Go code. By default, the number of `P`s equals the number of CPU cores (`GOMAXPROCS`).

```
M Goroutines:   [G1] [G2] [G3] [G4] [G5] [G6] ... [G100,000]
                     \    |    /        \    |    /
Go Scheduler:         \   |   /          \   |   /
N OS Threads:            [M1]               [M2]
                          │                  │
CPU Cores:             [Core 1]           [Core 2]
```

---

## 3. Work Stealing: The Secret to High Performance

Each logical processor `P` has its own **local run queue** of Goroutines:
1. When a Goroutine is created with `go func()`, it is pushed to the current `P`'s local queue.
2. If `P1` finishes all its Goroutines and becomes idle, it doesn't sleep.
3. Instead, it uses **Work Stealing**: it looks at `P2`'s queue and **steals half of its Goroutines**!
4. This ensures that every single CPU core is continuously 100% utilized with zero idle cores.

---

## 4. Syscall & I/O Handling (Network Poller)

What happens when a Goroutine makes a network call (like waiting for a database)?
* In Java: The OS thread blocks, wasting 1MB of memory.
* In Go: The Goroutine is detached from `M` and placed into the **Network Poller** (`epoll`/`kqueue`).
* The OS thread `M` immediately picks up another Goroutine to execute.
* When the network socket has data, the Network Poller wakes up `G` and puts it back into a `P` run queue!
