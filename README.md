# Go Backend Quest — Realms 1 to 7 and Integration Trial

This repository extends the original Gin + MongoDB Task Management API through all seven realms in the official DJ Unicode Task 1 brief. It also includes an Integration Trial combining multiple concepts in one running service.

## Requirements

- Go 1.23 or newer
- MongoDB local instance or MongoDB connection URI
- VS Code
- Postman, cURL, or the VS Code REST Client extension

## First-time setup

1. Extract the ZIP and open the `realm1-task-api` folder in VS Code. This is the folder containing `go.mod`.
2. Copy `.env.example` to a new file named `.env`.
3. Set `MONGO_URI` to your MongoDB connection string and set `JWT_SECRET` to a long, random secret. Keep `.env` private; it is ignored by Git.
4. In the terminal opened at the folder containing `go.mod`, run. This also generates `go.sum`, which should be committed to GitHub:

```bash
go mod tidy
gofmt -w .
go test ./...
```

5. Start MongoDB, then run:

```bash
go run .
```

The API listens at `http://localhost:8080` unless `PORT` is changed. The ZIP does not include a generated `go.sum` because dependency downloads were unavailable in the packaging environment; `go mod tidy` on your laptop will create it. Commit both `go.mod` and `go.sum`.

## API routes

| Method | Route | Purpose | Authentication |
|---|---|---|---|
| POST | `/auth/register` | Register a user | No |
| POST | `/auth/login` | Login and receive access/refresh tokens | No |
| POST | `/auth/refresh` | Rotate refresh token and receive a new pair | No |
| GET | `/tasks` | List the signed-in user's tasks | Bearer access token |
| GET | `/tasks/:id` | Read one of the signed-in user's tasks | Bearer access token |
| POST | `/tasks` | Create a task | Bearer access token |
| PUT/PATCH | `/tasks/:id` | Update a task | Bearer access token |
| DELETE | `/tasks/:id` | Delete a task | Bearer access token |
| GET | `/admin` | Demonstrate role-based access | Admin bearer token |
| GET | `/health` | Basic service health and uptime | No |
| GET | `/metrics` | In-memory usage and latency summary | No |

## Authentication flow

1. Register with `POST /auth/register` using JSON containing `email` and `password`.
2. Login with `POST /auth/login` using the same credentials.
3. Copy `access_token` and send it as `Authorization: Bearer ACCESS_TOKEN` to `/tasks`.
4. When the access token expires, send the refresh token to `POST /auth/refresh`. The refresh token is rotated; use the new refresh token returned by the response.
5. Public registration always assigns the `user` role. For a local admin-route demonstration, change a test user's `role` to `admin` directly in your local MongoDB database. Never let a public registration request choose its own role.

## Realm 3 architecture

- `handlers/` receives HTTP requests and writes responses.
- `services/` contains validation and application rules.
- `repositories/` defines the task repository interface and MongoDB implementation.
- `models/` contains data structures.
- `routes/` connects URL paths to handlers.
- `architecture/` demonstrates one interface implemented by two different formatter structs.

The application manually wires the Mongo repository into the service and the service into the handler in `main.go`.

## Realm 4 concurrency examples

The `concurrency/` package includes a worker pool, a context-aware simulated database operation, cancellation-aware goroutine work, a `select` timeout example, and two ways to coordinate a counter (mutex and channel). Run the worker-pool demonstration with:

```bash
go run ./cmd/concurrency
```

The other examples are small reusable functions in the package and are intended to be read and called from a Go program or tests.

## Realm 5 rate limiting

The task routes use an in-memory sliding-window limiter keyed by client IP and route pattern. A rejected request receives HTTP `429 Too Many Requests` and a `Retry-After` header. `ratelimit/limiter.go` also implements a token bucket from scratch for comparison.

This in-memory limiter is appropriate for a single-process learning project. In a multi-instance deployment, each server would have a separate memory map, so a shared store such as Redis or a gateway-level limiter would be needed. The in-memory maps also need expiry/cleanup in a long-running high-cardinality production deployment.

## Realm 6 usage monitoring

The monitoring middleware logs method, route, status code, and latency. It tracks request counts, error counts, total latency, and average latency per endpoint in memory. `/health` reports basic process health and uptime; `/metrics` returns the current counters and logs an endpoint summary.

These are learning metrics, not a replacement for production monitoring/metrics infrastructure. Restarting the process resets the in-memory counters.

## Realm 7 testing and errors

Run all automated tests with:

```bash
go test ./...
```

Run tests with the race detector using:

```bash
go test -race ./...
```

The tests include service/business-logic tests, table-driven validation tests, and HTTP tests using `httptest` for `/health` and `/metrics`. The service wraps a typed `FieldError`; handlers use `errors.Is` and `errors.As` to map errors to structured HTTP responses.

## Testing requests

Open `requests.http` with the VS Code REST Client extension, or import/copy the requests into Postman. The separate `curl-commands.md` contains cURL examples. Register and login first, then replace the token placeholders with the values returned by login. The task routes are protected, so requests without a valid Bearer access token should return 401.

To test the rate limiter, repeatedly send more than 60 requests to the same `/tasks` route from the same IP within one minute. A limited request should return 429 and include `Retry-After`.

## Integration Trial concepts included

The running API combines more than eight concepts from the assignment:

1. REST CRUD endpoints and JSON response envelopes.
2. Password hashing and JWT authentication.
3. Authentication middleware and role-based authorization.
4. Service/repository architecture with interfaces and manual dependency injection.
5. Request-scoped context timeouts for task operations.
6. Sliding-window per-IP rate limiting and 429 responses.
7. Request logging and per-endpoint usage/latency metrics.
8. Health endpoint.
9. Unit, table-driven, and HTTP tests.
10. Structured custom errors with wrapping and `errors.Is`/`errors.As`.

## Security and submission notes

- Never commit `.env`, database credentials, or real JWT secrets.
- `.env.example` contains placeholders only.
- Public registration assigns `user` role; it does not accept a role from the request.
- Refresh tokens are stored as SHA-256 hashes, not in plaintext.
- Before submitting, run `gofmt -w .`, `go test ./...`, and `go test -race ./...` on your machine and include the actual results in your submission notes.
