# ❓ Doubt 01: Port 8080 Collision & Codebase Architecture

---

## Part 1: What Does the Port Error Mean?

```
listen tcp :8080: bind: Only one usage of each socket address (protocol/network address/port) is normally permitted.
```

### The Explanation:
In networking, only **one single application** can listen on a specific port (like `8080`) on your computer at any one time.
This error means **another program is already running and using port 8080**. Common culprits:
* A Tomcat or Spring Boot server
* A Docker container
* A Jenkins server
* An earlier Go server that you forgot to stop

### How to Fix It:

#### Option A: Run on a different port (Fastest)
In PowerShell:
```powershell
$env:PORT="8081"; go run .
```
In Command Prompt (`cmd`):
```cmd
set PORT=8081 && go run .
```

#### Option B: Stop the process using port 8080
In PowerShell:
```powershell
# 1. Find the PID using port 8080
Get-NetTCPConnection -LocalPort 8080 | Select-Object LocalPort, OwningProcess

# 2. Kill the process using that PID
Stop-Process -Id <PID> -Force
```

---

## Part 2: How to Understand This Codebase (From Java / Spring)

In Spring Boot, the framework uses reflection and annotations (`@Autowired`, `@Service`, `@Repository`) to wire things automatically.
In Go, **there is zero hidden magic**. You manually instantiate structs and pass them into functions.

### Direct Comparison:

| Concept | Java / Spring Boot | This Go Project | Location |
|---|---|---|---|
| **Entrypoint** | `@SpringBootApplication` & `main()` | `app.Run()` | [`internal/app/app.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/app/app.go) |
| **Data Entity** | `@Entity` / POJO (`Student.java`) | `type Student struct` | [`internal/domain/student.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/domain/student.go) |
| **Request DTO** | `@RequestBody` DTO | `CreateStudentRequest` | [`internal/dto/student_dto.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/dto/student_dto.go) |
| **Data Access** | `JpaRepository<Student, String>` | `StudentRepository` interface | [`internal/repository/repository.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/repository/repository.go) |
| **Business Logic** | `@Service` (`StudentService.java`) | `type StudentService struct` | [`internal/service/student_service.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/service/student_service.go) |
| **Controllers** | `@RestController` | `type StudentHandler struct` | [`internal/handler/student_handler.go`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/handler/student_handler.go) |
| **Interceptors** | `HandlerInterceptor` / Filters | Middlewares (Logger, CORS, Recoverer) | [`internal/middleware/`](file:///C:/Users/Raghav%20Singla/Desktop/linux/java-spring-learn/internal/middleware) |
