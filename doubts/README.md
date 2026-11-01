# ❓ Doubts & Learning Q&A Archive

This folder contains dedicated, easy-to-read answers to all the questions asked while building this Go REST API project.

---

## 📑 Table of Contents

1. [**01. Port Collision & Codebase Architecture**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/01_port_collision_and_architecture.md)
   * *What does "bind: Only one usage of each socket address" mean?*
   * *How do I understand this Go codebase coming from Java / Spring Boot?*

2. [**02. Adding a GET API at the Root `/` Endpoint**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/02_root_endpoint_and_routing.md)
   * *Why `GET /{$}` instead of `GET /` in Go 1.22+?*
   * *How is it wired into the router?*

3. [**03. Why Were There Two `main.go` Files?**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/03_why_two_main_files.md)
   * *Why `cmd/server/main.go` vs root `main.go`?*
   * *Standard Go project layout explained.*

4. [**04. Where and How to Use Goroutines in a Backend API**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/04_goroutines_where_and_how_to_use.md)
   * *What are goroutines and how do they work?*
   * *Where are they already running in our project?*
   * *Real-world examples: Fire-and-forget emails, concurrent fan-out.*

5. [**05. Go vs Node.js vs Java: Key Differences & Benefits**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/05_go_vs_nodejs_vs_java.md)
   * *Detailed comparison of memory, startup speed, concurrency, and deployment.*
   * *Why companies choose Go over Node.js and Java.*

6. [**06. Why Go Uses `error` and `if err != nil` (Instead of `try / catch`)**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/06_why_errors_and_err_not_nil.md)
   * *Why does Go not have `try / catch / throw`?*
   * *The philosophy of explicit error handling.*
   * *Comparison with Java/JavaScript exception handling.*

7. [**07. What Does `defer` Mean? And What Are `*` and `&`?**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/07_defer_pointers_and_memory.md)
   * *How pointers work in Go (`&` address-of vs `*` dereference).*
   * *Why Go uses pointers (mutability, efficiency, optional fields in PATCH).*
   * *What `defer` does and why it prevents memory leaks and deadlocks.*

8. [**08. What Is a Mutex? (`sync.Mutex` & `sync.RWMutex`)**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/08_mutex_explained.md)
   * *The single-restroom lock analogy.*
   * *Why maps crash without mutexes (`fatal error: concurrent map writes`).*
   * *Difference between `sync.Mutex` and `sync.RWMutex` (readers vs writers).*

9. [**09. What Is `context.Context` in Go?**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/09_context_explained.md)
   * *The mission backpack analogy.*
   * *Why context prevents wasted database and CPU work on cancelled requests.*
   * *Timeouts, cancellation signals, and request-scoped values (`X-Request-ID`).*

10. [**10. What Are Closures in Go?**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/10_closures_explained.md)
    * *How functions capture variables from outer scopes.*
    * *Counter generator example.*
    * *Real-world usage: HTTP middleware factories and goroutines.*

11. [**11. Production Scenes & Real-World Case Studies of Using Go**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/11_production_scenes_and_case_studies.md)
    * *Case studies: Uber, Twitch, Monzo Bank, Netflix, Docker/Kubernetes.*
    * *Concrete metrics: Latency drop from 100ms to 5ms, 80% RAM reduction.*
    * *The 4 ideal production scenes where Go is the uncontested winner.*

12. [**12. Disk Size vs RAM Usage — What Does "~30MB in RAM" Really Mean?**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/12_ram_usage_and_runtime_footprint.md)
    * *The difference between file size on disk (SSD) and working memory (RAM).*
    * *Why Node.js takes ~100MB RAM (V8 browser engine + AST parsing).*
    * *Why Java takes ~500MB RAM (JVM Heap + Spring proxies).*
    * *What a "cloud node" is and how packing 300 Go services saves thousands of dollars.*

13. [**13. Concurrency Deep Dive — How Node.js, Java, and Go Handle 3-Second Requests**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/13_concurrency_deep_dive_node_vs_java_vs_go.md)
    * *The 3-step scenario: 1s DB query, 1s async API, 1s sync CPU math.*
    * *Why Node.js freezes on CPU tasks despite its async event loop.*
    * *Why Java's thread-per-request model burns gigabytes of RAM for thread stacks.*
    * *How Go's M:N scheduler handles 5,000 requests in just 10MB of RAM.*

14. [**14. The Other Side of the Coin — Why Isn't Go Used for Everything?**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/14_why_not_go_tradeoffs_and_weaknesses.md)
    * *Why enterprise giants still choose Java (30-year ecosystem, Hibernate, OOP, Virtual Threads).*
    * *Why startups choose Node.js / TypeScript (Fullstack JS, MVP velocity, Next.js SSR).*
    * *The real downsides of Go (`if err != nil` boilerplate, no inheritance, minimal syntax).*
    * *The ultimate decision matrix: When to pick Go vs Java vs Node vs Python.*

15. [**15. The M:N Scheduler Model**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/15_the_mn_scheduler_model.md)
    * *The GMP triad (Goroutines, Machines, Processors) and work stealing.*
    * *Comparison with 1:1 (Java) and 1:N (Node.js) models.*

16. [**16. Go Interview Questions & Mastery**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/16_go_interview_questions_mastery.md)
    * *Top Senior/Mid Go interview questions with exact answers.*
    * *Escape analysis, channel internals, data race detection, and slice growth.*

17. [**17. How to Present and Explain This Go Project in Interviews**](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/doubts/17_how_to_explain_this_project_in_interviews.md)
    * *The 30-second elevator pitch.*
    * *Architectural walkthrough of every layer and the engineering "why".*
    * *Top follow-up interview questions and ideal answers.*
