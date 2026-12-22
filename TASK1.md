# TASK 1 — Go Backend Quest (Realms 1–7)

> **Important:** The code snippets and explanation drafts below are learning notes based on this repository. The assignment asks for explanations in your own words. After running and understanding each feature, edit every “Explanation draft” so it reflects what you personally understood and tested. Do not submit an explanation you cannot explain in a mentor discussion.

## XP tracker

- Realm 1: 4 quests × 10 XP + boss 15 XP = 55 XP
- Realm 2: 5 quests × 10 XP + boss 15 XP = 65 XP
- Realm 3: 4 quests × 10 XP + boss 15 XP = 55 XP
- Realm 4: 5 quests × 10 XP + boss 15 XP = 65 XP
- Realm 5: 4 quests × 10 XP + boss 15 XP = 55 XP
- Realm 6: 4 quests × 10 XP + boss 15 XP = 55 XP
- Realm 7: 5 quests × 10 XP + boss 15 XP = 65 XP
- Final Integration Trial = 35 XP
- **Total available: 450 XP**

Only tick a box and add XP after you have run the code, tested the relevant behaviour, and rewritten the explanation in your own words.

---

# Realm 1 — REST API & CRUD

## Q1.1 — REST API structure (10 XP)

**Code location:** `routes/task_routes.go`

```go
func TaskRoutes(router *gin.Engine, taskHandler *handlers.TaskHandler) {
    tasks := router.Group("/tasks")
    tasks.GET("", taskHandler.GetAll)
    tasks.GET("/:id", taskHandler.GetByID)
    tasks.POST("", taskHandler.Create)
    tasks.PUT("/:id", taskHandler.Update)
    tasks.PATCH("/:id", taskHandler.Update)
    tasks.DELETE("/:id", taskHandler.Delete)
}
```

**Explanation draft — rewrite in your own words:** The task routes connect HTTP methods and URL paths to the functions that handle task requests. GET reads data, POST creates a task, PUT/PATCH updates it, and DELETE removes it. Keeping the route definitions together makes it easier to see which operations the API supports.

- [ ] Tested and explained — 10 XP

## Q1.2 — Full CRUD with separate handlers (10 XP)

**Code location:** `handlers/task_handler.go`

```go
func (h *TaskHandler) GetAll(c *gin.Context) {
    tasks, err := h.service.GetAll(c.Request.Context(), c.GetString("user_id"))
    if err != nil {
        taskError(c, err)
        return
    }
    taskResponse(c, http.StatusOK, true, "Tasks found", tasks)
}
```

**Explanation draft:** Each CRUD operation has its own handler method. The handler receives the HTTP request, calls the service to perform the operation, handles any error, and sends a JSON response. The service keeps the actual application logic out of the HTTP layer.

- [ ] Tested and explained — 10 XP

## Q1.3 — Request validation and HTTP status codes (10 XP)

**Code location:** `services/task_service.go`, `handlers/task_handler.go`

```go
func ValidateCreateTaskRequest(request models.CreateTaskRequest) error {
    if strings.TrimSpace(request.Title) == "" {
        return &FieldError{Field: "title", Message: "is required", Cause: ErrTitleRequired}
    }
    return nil
}
```

**Explanation draft:** The API checks incoming data before trying to save it. A missing or invalid field should produce a 400 response, a successful creation should produce 201, a successful read or update should produce 200, and a missing task should produce 404. These status codes tell the client what happened without having to guess from the message.

- [ ] Tested and explained — 10 XP

## Q1.4 — Standard JSON response and endpoint testing (10 XP)

**Code location:** `handlers/task_handler.go`

```go
func taskResponse(c *gin.Context, status int, success bool, message string, data interface{}) {
    c.JSON(status, gin.H{
        "success": success,
        "message": message,
        "data": data,
    })
}
```

**Explanation draft:** Every task response uses the same outer JSON fields, so a frontend can handle successful and failed requests in a predictable way. I tested the endpoints with Postman or the saved requests and cURL commands, including both successful requests and invalid or missing IDs.

- [ ] Tested and explained — 10 XP

## Realm 1 Boss — Consistent responses and status codes (15 XP)

**Explanation draft:** A consistent response shape means the client knows where to find the result, message, and success flag for every request. Correct HTTP status codes provide a standard signal about whether the request succeeded, the input was invalid, the resource was missing, or the server failed. This makes client-side error handling easier and makes an API less confusing to integrate.

- [ ] Explained in my own words — 15 XP

---

# Realm 2 — Authentication & Authorization

## Q2.1 — Registration and password hashing (10 XP)

**Code location:** `controllers/auth_controller.go`

```go
hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
if err != nil {
    sendAuthResponse(c, http.StatusInternalServerError, false, "Could not secure password", nil)
    return
}
```

**Explanation draft:** Registration receives a user's email and password, validates them, hashes the password with bcrypt, and stores the hash in MongoDB. The original password is not saved. Hashing protects users if the database is exposed because the stored value is not the original password.

- [ ] Tested and explained — 10 XP

## Q2.2 — Login and password verification (10 XP)

**Code location:** `controllers/auth_controller.go`

```go
if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
    sendAuthResponse(c, http.StatusUnauthorized, false, "Invalid email or password", nil)
    return
}
```

**Explanation draft:** During login, the server finds the account using the email and compares the submitted password with the saved bcrypt hash. It does not decrypt the hash. If the comparison fails, the server returns an unauthorized response; if it succeeds, the server can issue tokens.

- [ ] Tested and explained — 10 XP

## Q2.3 — JWT access token generation and validation (10 XP)

**Code location:** `auth/token.go`

```go
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
return token.SignedString([]byte(secret))
```

**Explanation draft:** After a successful login, the server signs a JWT containing identifying claims and an expiry time. A protected endpoint checks the signature and expiry before trusting the claims. The signing secret comes from an environment variable rather than being written directly in the source code.

- [ ] Tested and explained — 10 XP

## Q2.4 — Refresh token flow (10 XP)

**Code location:** `controllers/auth_controller.go`, `auth/token.go`

```go
tokenRecord := models.RefreshToken{
    UserID: user.ID,
    TokenHash: auth.HashRefreshToken(refreshToken),
    ExpiresAt: now.Add(auth.RefreshTokenDuration()),
    CreatedAt: now,
}
```

**Explanation draft:** The access token is short-lived and is sent with normal API requests. The refresh token lasts longer and is used only to request a new token pair. The server stores a hash of the refresh token and rotates it when it is used, so the old refresh token cannot simply be reused.

- [ ] Tested and explained — 10 XP

## Q2.5 — Authentication middleware and role checks (10 XP)

**Code location:** `middleware/auth_middleware.go`

```go
claims, err := auth.ValidateAccessToken(tokenString)
if err != nil {
    c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false})
    return
}
c.Set("user_id", claims.Subject)
c.Next()
```

**Explanation draft:** Authentication middleware reads the Bearer token from the Authorization header and validates it before allowing the request to continue. The role middleware checks whether the authenticated user has the required role. Authentication proves who the user is; authorization checks what that user is allowed to do.

- [ ] Tested and explained — 10 XP

## Realm 2 Boss — Authentication vs authorization; access vs refresh tokens (15 XP)

**Explanation draft:** Authentication is checking a user's identity, while authorization is checking whether that user has permission to perform an action. Access tokens are short-lived so that a stolen token has a limited useful lifetime. Refresh tokens are separate because they can be used to obtain a new access token without making every access token long-lived; refresh tokens can also be stored, expired, and rotated by the server.

- [ ] Explained in my own words — 15 XP

---

# Realm 3 — Interfaces & Backend Architecture

## Q3.1 — Interface implemented by two structs (10 XP)

**Code location:** `architecture/formatter.go`

```go
type TaskFormatter interface {
    Format(task models.Task) string
}

type PlainTextFormatter struct{}
type CompactFormatter struct{}
```

**Explanation draft:** `TaskFormatter` is a contract requiring a `Format` method. Both formatter structs implement that method, so a function can accept the interface and work with either implementation. This is polymorphism: the caller depends on the behaviour rather than a particular concrete type.

- [ ] Tested and explained — 10 XP

## Q3.2 — Service and repository layers (10 XP)

**Code location:** `services/task_service.go`, `repositories/task_repository.go`

```go
type TaskRepository interface {
    Create(ctx context.Context, task models.Task) error
    GetAll(ctx context.Context, userID primitive.ObjectID) ([]models.Task, error)
}
```

**Explanation draft:** The service layer contains application rules and validation, while the repository layer handles database operations. The service calls repository methods instead of writing MongoDB queries itself. This separation keeps database details away from the business logic.

- [ ] Tested and explained — 10 XP

## Q3.3 — Manual dependency injection (10 XP)

**Code location:** `main.go`

```go
taskRepository := repositories.NewTaskRepository(database.TaskCollection)
taskService := services.NewTaskService(taskRepository)
taskHandler := handlers.NewTaskHandler(taskService)
```

**Explanation draft:** Dependency injection means giving a component the dependency it needs instead of making it create that dependency internally. The main function constructs the repository, passes it to the service, and then passes the service to the handler. This makes the layers easier to replace and test.

- [ ] Tested and explained — 10 XP

## Q3.4 — Package and folder organization (10 XP)

**Code location:** Project folders `handlers/`, `services/`, `repositories/`, `models/`, `routes/`, `middleware/`

```go
package services

type taskService struct {
    repository repositories.TaskRepository
}
```

**Explanation draft:** The project is split into packages based on responsibility. Models describe data, routes connect URLs, handlers deal with HTTP, services contain business rules, and repositories access MongoDB. This makes the codebase easier to navigate and maintain as it grows.

- [ ] Tested and explained — 10 XP

## Realm 3 Boss — Why interfaces help testing and swapping implementations (15 XP)

**Explanation draft:** An interface lets a component depend on a set of methods instead of a specific implementation. In tests, a fake repository can replace the MongoDB repository. Later, another database implementation can satisfy the same interface without requiring the service logic to be rewritten.

- [ ] Explained in my own words — 15 XP

---

# Realm 4 — Context & Concurrency

## Q4.1 — Context timeout (10 XP)

**Code location:** `concurrency/context_demo.go`

```go
func SimulatedDatabaseCall(ctx context.Context, delay time.Duration) error {
    timer := time.NewTimer(delay)
    defer timer.Stop()
    select {
    case <-timer.C:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

**Explanation draft:** A context carries cancellation and deadline information through a call. The simulated operation waits for either its work timer or the context to finish. If the caller's timeout happens first, the function stops waiting and returns the context error.

- [ ] Tested and explained — 10 XP

## Q4.2 — Cancel a goroutine (10 XP)

**Code location:** `concurrency/context_demo.go`

```go
select {
case <-ctx.Done():
    return
case job, open := <-jobs:
    if !open {
        return
    }
}
```

**Explanation draft:** A goroutine can listen for the context's Done channel. When the parent cancels the context, the goroutine receives that signal and exits instead of continuing unnecessary work. Cancellation is cooperative, so the goroutine must check for it.

- [ ] Tested and explained — 10 XP

## Q4.3 — Select with multiple channels and timeout (10 XP)

**Code location:** `concurrency/context_demo.go`

```go
select {
case value := <-result:
    return value, nil
case <-timer.C:
    return "", errors.New("operation timed out")
}
```

**Explanation draft:** `select` waits until one of its channel cases can proceed. Here the function either receives a result or the timer fires. This prevents the caller from waiting forever when no result arrives.

- [ ] Tested and explained — 10 XP

## Q4.4 — Worker pool with goroutines, channel and WaitGroup (10 XP)

**Code location:** `concurrency/demo.go`

```go
for worker := 1; worker <= 3; worker++ {
    waitGroup.Add(1)
    go func() {
        defer waitGroup.Done()
        for number := range jobs {
            results <- number * 2
        }
    }()
}
```

**Explanation draft:** A worker pool starts a fixed number of goroutines that take jobs from a shared channel. The WaitGroup lets the main function wait until all workers finish. This controls the number of concurrent workers instead of starting an unlimited goroutine for every job.

- [ ] Tested and explained — 10 XP

## Q4.5 — Mutex and channel approaches to shared state (10 XP)

**Code location:** `concurrency/demo.go`, `concurrency/counter_demo.go`

```go
mutex.Lock()
completed++
mutex.Unlock()
```

```go
updates <- 1
```

**Explanation draft:** A mutex protects shared memory by allowing only one goroutine at a time to update the counter. The channel version sends update messages to one goroutine that owns the counter. A mutex is often direct for protecting shared data, while channels are useful when goroutines communicate by passing work or values.

- [ ] Tested and explained — 10 XP

## Realm 4 Boss — Mutex or channels? (15 XP)

**Explanation draft:** I would use a mutex when several goroutines need safe access to the same shared data structure and the critical section is small. I would use channels when goroutines need to communicate, hand off work, or transfer ownership of values. The best choice depends on whether the problem is shared-state protection or communication and coordination.

- [ ] Explained in my own words — 15 XP

---

# Realm 5 — Rate Limiting

## Q5.1 — Token bucket from scratch (10 XP)

**Code location:** `ratelimit/limiter.go`

```go
elapsed := now.Sub(client.lastFilled).Seconds()
client.tokens = math.Min(l.capacity, client.tokens+elapsed*l.refill)
if client.tokens < 1 {
    return false
}
client.tokens--
return true
```

**Explanation draft:** Each client has a bucket with a maximum number of tokens. Requests consume one token, and tokens are added back over time at a fixed refill rate. This allows a limited burst while still controlling the average request rate.

- [ ] Tested and explained — 10 XP

## Q5.2 — Sliding window limiter (10 XP)

**Code location:** `ratelimit/sliding_window.go`

```go
cutoff := now.Add(-l.window)
for _, requestTime := range previous {
    if requestTime.After(cutoff) {
        active = append(active, requestTime)
    }
}
```

**Explanation draft:** A sliding window counts requests that happened during the most recent time period. Old request timestamps are removed as time moves forward. Unlike a fixed window, the quota does not reset all at once at a fixed boundary, so it reduces sudden bursts around a reset.

- [ ] Tested and explained — 10 XP

## Q5.3 — Per-IP and per-endpoint rate limiting (10 XP)

**Code location:** `middleware/rate_limit_middleware.go`

```go
key := c.ClientIP() + "|" + c.FullPath()
allowed, retryAfter := limiter.Allow(key)
```

**Explanation draft:** The limiter creates a separate counter key using the client's IP and the route pattern. This means one client reaching one endpoint consumes that endpoint's quota, while a different IP or route has a separate quota. The request identity and route are both important to make the limit fair.

- [ ] Tested and explained — 10 XP

## Q5.4 — Middleware and HTTP 429 (10 XP)

**Code location:** `middleware/rate_limit_middleware.go`, `routes/task_routes.go`

```go
c.Header("Retry-After", strconv.Itoa(seconds))
c.JSON(http.StatusTooManyRequests, gin.H{
    "success": false,
    "message": "Rate limit exceeded. Try again later.",
    "data": nil,
})
c.Abort()
```

**Explanation draft:** The middleware checks the request before the task handler runs. If the client has exceeded its quota, it stops the request and returns HTTP 429. The Retry-After header tells the client how long to wait before trying again.

- [ ] Tested and explained — 10 XP

## Realm 5 Boss — Token bucket vs sliding window (15 XP)

**Explanation draft:** A token bucket is useful when an API should allow a short burst of requests but still refill capacity at a steady rate. A sliding window is useful when the requirement is to keep the number of requests within a moving time period. The token bucket models capacity and refill; the sliding window counts recent requests directly.

- [ ] Explained in my own words — 15 XP

---

# Realm 6 — Usage Monitoring

## Q6.1 — Request logging middleware (10 XP)

**Code location:** `monitoring/metrics.go`

```go
start := time.Now()
c.Next()
latency := time.Since(start)
status := c.Writer.Status()
log.Printf("method=%s path=%s status=%d latency=%s", c.Request.Method, path, status, latency)
```

**Explanation draft:** The middleware records the start time, lets the handler run, and then measures how long the request took. It logs the HTTP method, matched route, response status, and latency. This helps investigate what happened during a request.

- [ ] Tested and explained — 10 XP

## Q6.2 — Latency per endpoint and summary (10 XP)

**Code location:** `monitoring/metrics.go`

```go
stats.TotalLatency += latency
stats.Average = time.Duration(int64(stats.TotalLatency) / int64(stats.Requests))
```

**Explanation draft:** The metrics structure stores total latency and request count for each method and route. It calculates the average by dividing total latency by the number of requests. The `/metrics` handler logs a summary and returns the current snapshot.

- [ ] Tested and explained — 10 XP

## Q6.3 — Error counts and endpoint usage counts (10 XP)

**Code location:** `monitoring/metrics.go`

```go
stats.Requests++
if status >= http.StatusBadRequest {
    stats.Errors++
}
```

**Explanation draft:** The service keeps an in-memory record for each endpoint. Every request increases its request count, and responses with an error status increase its error count. A mutex protects the map because multiple requests may update it at the same time.

- [ ] Tested and explained — 10 XP

## Q6.4 — Health endpoint (10 XP)

**Code location:** `monitoring/metrics.go`

```go
router.GET("/health", func(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "message": "Service is healthy",
        "data": gin.H{"status": "ok"},
    })
})
```

**Explanation draft:** The health endpoint gives a simple response that can be used to check whether the HTTP service is responding. It returns a success status and basic uptime information. A production health check may also verify dependencies such as the database, depending on the deployment's requirements.

- [ ] Tested and explained — 10 XP

## Realm 6 Boss — Logs vs metrics (15 XP)

**Explanation draft:** Logs describe individual events and are useful when investigating a specific request or error. Metrics are numeric measurements collected over time, such as request counts, error rates, and latency. I would use logs to understand what happened in one event and metrics to understand trends or service health across many requests.

- [ ] Explained in my own words — 15 XP

---

# Realm 7 — Testing & Error Handling

## Q7.1 — Unit test for service/business logic (10 XP)

**Code location:** `services/task_service_test.go`

```go
func TestTaskServiceCreate(t *testing.T) {
    repository := &fakeTaskRepository{}
    service := NewTaskService(repository)
    _, err := service.Create(context.Background(), primitive.NewObjectID().Hex(), models.CreateTaskRequest{Title: "Learn Go"})
    if err != nil {
        t.Fatalf("Create returned an unexpected error: %v", err)
    }
}
```

**Explanation draft:** This test calls the service function directly and uses a fake repository instead of a real MongoDB connection. It checks that valid input creates a task and that the service passes the task to the repository. This tests business logic without depending on an external database.

- [ ] Tested and explained — 10 XP

## Q7.2 — HTTP tests with httptest for at least two endpoints (10 XP)

**Code location:** `monitoring/metrics_test.go`

```go
request := httptest.NewRequest(http.MethodGet, test.path, nil)
response := httptest.NewRecorder()
router.ServeHTTP(response, request)
if response.Code != http.StatusOK {
    t.Fatalf("expected status 200, got %d", response.Code)
}
```

**Explanation draft:** `httptest` creates an HTTP request and records the response without starting a real server. The test sends requests to the health and metrics routes and checks their status codes. This verifies the HTTP handlers and routing in an automated way.

- [ ] Tested and explained — 10 XP

## Q7.3 — Table-driven tests (10 XP)

**Code location:** `services/task_service_test.go`

```go
tests := []struct {
    name    string
    request models.CreateTaskRequest
    wantErr bool
}{
    {name: "valid title", request: models.CreateTaskRequest{Title: "Read Go docs"}},
    {name: "empty title", request: models.CreateTaskRequest{Title: ""}, wantErr: true},
}
```

**Explanation draft:** A table-driven test stores multiple input cases and expected outcomes in a slice, then runs the same test logic for every case. It reduces repeated code and makes it easier to add edge cases such as empty input or whitespace-only input.

- [ ] Tested and explained — 10 XP

## Q7.4 — Custom error type and error wrapping (10 XP)

**Code location:** `services/task_service.go`

```go
type FieldError struct {
    Field   string
    Message string
    Cause   error
}

func (e *FieldError) Unwrap() error {
    return e.Cause
}
```

**Explanation draft:** `FieldError` is a custom error type that carries information about which field failed validation. Its `Unwrap` method exposes the underlying cause, and `fmt.Errorf` with `%w` adds context while preserving the original error. `errors.As` can retrieve the custom type, while `errors.Is` can check for a known underlying error.

- [ ] Tested and explained — 10 XP

## Q7.5 — Structured API errors (10 XP)

**Code location:** `handlers/task_handler.go`

```go
case errors.Is(err, services.ErrTaskNotFound):
    taskResponse(c, http.StatusNotFound, false, services.ErrTaskNotFound.Error(), nil)
```

**Explanation draft:** The handler checks the type or identity of an error and converts it into a consistent JSON response. Validation errors become 400 responses, missing tasks become 404 responses, and unexpected failures become a generic 500 response. The client receives a useful status and message without exposing internal server details.

- [ ] Tested and explained — 10 XP

## Realm 7 Boss — Explicit error wrapping vs exceptions (15 XP)

**Explanation draft:** Go functions commonly return errors as values, so the caller must decide how to handle a failure. Wrapping an error with `%w` adds context without losing the original error. `errors.Is` checks whether an error chain contains a particular sentinel error, while `errors.As` finds a value of a particular error type. These are safer than comparing error message strings because messages can change and wrapping adds context.

- [ ] Explained in my own words — 15 XP

---

# Final Boss — Integration Trial (35 XP)

**Main implementation:** `main.go`, `routes/`, `handlers/`, `services/`, `repositories/`, `middleware/`, `monitoring/`, `ratelimit/`, `concurrency/`, and test files.

The running service combines more than eight concepts: REST CRUD, password hashing, JWT authentication, role-based authorization, service/repository layers, interfaces and dependency injection, context timeouts, worker-pool concurrency examples, rate limiting, request logging, usage metrics, health checks, unit tests, table-driven tests, HTTP tests, and structured errors.

**Explanation draft:** The Integration Trial brings the earlier concepts together in one task API. A user registers and logs in, receives tokens, and uses an access token to call protected task routes. The task request travels through middleware, handler, service, and repository layers. Context deadlines limit database operations, rate limiting controls repeated requests, and monitoring records request status and latency. Automated tests check service rules and HTTP endpoints.

- [ ] Run the complete service and verify the integrated flow — 35 XP

---

## Final verification checklist

- [ ] I have rewritten every explanation in my own words.
- [ ] Every code snippet I reference exists in the repository and compiles.
- [ ] I have tested the Realm 1 CRUD endpoints.
- [ ] I have tested registration, login, refresh, protected routes, and the admin role check.
- [ ] I have tested the rate limiter and observed a 429 response with `Retry-After`.
- [ ] I have checked `/health` and `/metrics`.
- [ ] `go test ./...` passes.
- [ ] `go test -race ./...` passes.
- [ ] I have added actual test evidence and updated the XP total.
- [ ] I have removed secrets and confirmed `.env` is not tracked by Git.

**XP earned so far:** 0 / 450 XP (update this only after completing and verifying the work).
