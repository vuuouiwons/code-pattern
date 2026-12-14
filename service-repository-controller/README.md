# Service-Repository-Controller REST API (Go + Gin + GORM)

Welcome! This project is a production-style REST API built with **Go**, **Gin** (web framework), and **GORM** (ORM for databases), organized using the classic **3-Layer Architecture: Controller -> Service -> Repository**.

If you are a junior software engineer, this is one of the most common patterns you will see in real-world backend teams (in Go, Java Spring, Node/NestJS, C#, etc.). This guide breaks down how every folder fits together and how a request moves through the application.

---

## Table of Contents

1. [What Does This App Do?](#what-does-this-app-do)
2. [Understanding Controller -> Service -> Repository](#understanding-controller---service---repository)
3. [Project Folder Structure](#project-folder-structure)
4. [Request Walkthrough: Tracing a Request Step by Step](#request-walkthrough-tracing-a-request-step-by-step)
5. [Quick Start (Run Locally)](#quick-start-run-locally)
6. [Environment Variables](#environment-variables)
7. [API Endpoints & Examples](#api-endpoints--examples)
8. [Running Tests](#running-tests)
9. [How to Add a New Feature](#how-to-add-a-new-feature)

---

## What Does This App Do?

This API provides:

- **User Authentication**: Sign up (`POST /api/v1/auth/register`) with `bcrypt`-hashed passwords and log in (`POST /api/v1/auth/login`) to receive a signed **JWT (JSON Web Token)**.
- **Protected Data CRUD (Bulk Operations)**: Endpoints guarded by JWT middleware to bulk-create records, list all records, fetch one record by ID, atomically bulk-update records in a transaction, and bulk-delete records by ID.

By default, it uses **SQLite** (a local file `app.db`) so you can run it immediately with zero database setup, and you can switch to **PostgreSQL** via environment variables.

---

## Understanding Controller -> Service -> Repository

Think of this architecture like a restaurant:

- **Controller (`internal/controller`) = The Waiter**: Takes the customer's HTTP request, checks that the order is valid (JSON validation), hands it to the kitchen, and formats the response (HTTP status codes + JSON).
- **Service (`internal/service`) = The Chef**: Contains the actual business logic (normalizing emails, hashing passwords with `bcrypt`, creating/verifying JWT tokens, mapping DTOs to models).
- **Repository (`internal/repository`) = The Pantry / Storage**: Talks directly to the database using GORM (SQL queries and transactions). It doesn't know anything about HTTP or business rules.

```text
HTTP Client
    |
    v
[ Router & JWT Middleware ]   internal/router, internal/middleware
    |
    v
[ Controller Layer ]          internal/controller   (HTTP parsing, validation, status codes)
    |  (calls Service interface)
    v
[ Service Layer ]             internal/service      (Business logic, bcrypt, JWT, error translation)
    |  (calls Repository interface)
    v
[ Repository Layer ]          internal/repository   (GORM queries & database transactions)
    |
    v
Database (SQLite / PostgreSQL)
```

### Key Concepts Used in This Project

- **Interfaces & Dependency Injection**: Each layer exposes a Go `interface` (e.g., `DataRepository`, `DataService`, `DataController`) and accepts its dependency through a constructor (`NewDataService(dataRepo)`). This makes it easy to swap implementations or write unit tests with mocks.
- **DTOs vs. Database Models**:
  - **Models (`internal/model`)** represent database tables with GORM tags (`User`, `Data`).
  - **DTOs (`internal/dto`)** represent the exact JSON shapes accepted from or returned to API clients (`RegisterRequest`, `LoginResponse`, `DataResponse`). Keeping them separate prevents accidentally leaking sensitive fields like `User.Password` or letting clients overwrite database fields they shouldn't touch.
- **Strict Layer Boundaries**:
  - Controllers **never** talk directly to Repositories or GORM.
  - Services **never** touch `*gin.Context` or HTTP status codes.
  - Repositories **never** contain business logic like password hashing.

---

## Project Folder Structure

```text
service-repository-controller/
├── cmd/
│   └── api/
│       └── main.go                   # Entry point: loads config, connects DB, wires layers, graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go                 # Reads & validates environment variables (.env supported)
│   ├── database/
│   │   └── database.go               # Opens SQLite or PostgreSQL GORM connection & runs AutoMigrate
│   ├── model/                        # GORM database models (tables)
│   │   ├── user.go                   # User table schema (ID, Email, Password with json:"-")
│   │   └── data.go                   # Data table schema (ID, Data1, Data2, Data3)
│   ├── dto/                          # Data Transfer Objects (request validation & response shaping)
│   │   ├── auth_dto.go               # RegisterRequest, LoginRequest, UserResponse, LoginResponse
│   │   └── data_dto.go               # Create/Update/Delete DTOs, validation wrappers, DataResponse
│   ├── repository/                   # LAYER 3: Database access via GORM
│   │   ├── errors.go                 # Repository errors (ErrNotFound, ErrDuplicateKey)
│   │   ├── user_repository.go        # Create, FindByEmail, FindByID
│   │   └── data_repository.go        # BulkCreate, FindAll, FindByID, transactional BulkUpdate, BulkDelete
│   ├── service/                      # LAYER 2: Business logic
│   │   ├── errors.go                 # Service errors (ErrEmailAlreadyExists, ErrInvalidCredentials, etc.)
│   │   ├── auth_service.go           # Register, Login, bcrypt hashing, HS256 JWT generation & validation
│   │   └── data_service.go           # Orchestrates Data CRUD & maps DTOs <-> models
│   ├── controller/                   # LAYER 1: HTTP handlers
│   │   ├── auth_controller.go        # Handles /api/v1/auth/register and /api/v1/auth/login
│   │   ├── data_controller.go        # Handles /api/v1/data CRUD endpoints
│   │   └── validation.go             # Formats validator errors into readable field error messages
│   ├── middleware/
│   │   └── jwt_middleware.go         # Extracts & verifies Bearer JWT, sets "userID" in Gin context
│   └── router/
│       └── router.go                 # Wires Gin engine, /healthz, public auth routes & protected data routes
├── pkg/
│   └── response/
│       └── response.go               # Standardized JSON envelope (Success, Error, AbortWithError)
├── test/
│   └── router_test.go                # End-to-end integration tests with in-memory SQLite
├── .env.example                      # Sample environment configuration
├── go.mod                            # Go module & dependencies
└── PROMPT.md                         # Original architecture specification
```

---

## Request Walkthrough: Tracing a Request Step by Step

Let's trace `PUT /api/v1/data` (Atomic Bulk Update) from start to finish:

1. **Router (`internal/router/router.go`)** matches `PUT /api/v1/data` and runs `middleware.JWTAuth` before the controller.
2. **JWT Middleware (`internal/middleware/jwt_middleware.go`)** checks for `Authorization: Bearer <token>`, calls `AuthService.ValidateToken(token)`, and saves `userID` into Gin's context (`c.Set("userID", userID)`). If anything is invalid, it aborts with `401 Unauthorized`.
3. **Controller (`internal/controller/data_controller.go`)** parses the JSON array into `[]dto.UpdateDataRequest` and validates it using `dto.BulkUpdateDataValidation` (ensuring at least 1 item and every item has a non-zero `id`). It then calls `dataService.BulkUpdate(...)`.
4. **Service (`internal/service/data_service.go`)** converts `[]dto.UpdateDataRequest` to `[]model.Data` and calls `dataRepo.BulkUpdate(...)`. If the repository returns `repository.ErrNotFound`, the service translates it to `service.ErrDataNotFound`.
5. **Repository (`internal/repository/data_repository.go`)** runs a **GORM database transaction** (`db.Transaction(...)`):
   - Updates each row by `id`.
   - If any target ID does not exist (`RowsAffected == 0`), it returns `repository.ErrNotFound`, which automatically **rolls back the entire transaction** so none of the other items are modified!
6. **Controller** checks the error: if `service.ErrDataNotFound`, it sends `404 Not Found` using `pkg/response`; otherwise it sends `200 OK` with the updated records.

---

## Quick Start (Run Locally)

### Prerequisites

- **Go** installed (see `go.mod` for the target version)
- *(Optional)* **PostgreSQL** if you prefer Postgres over the default SQLite database

### 1. Configure environment variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

*(On Windows PowerShell: `Copy-Item .env.example .env`)*

The defaults use SQLite (`app.db`), so no external database setup is needed to get started.

### 2. Download dependencies and start the server

```bash
go mod download
go run ./cmd/api
```

You should see:

```text
server listening on http://localhost:8080 (driver=sqlite)
```

### 3. Verify it is running

```bash
curl http://localhost:8080/healthz
```

Expected response:

```json
{
  "success": true,
  "message": "OK",
  "data": {
    "status": "healthy"
  }
}
```

---

## Environment Variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `APP_PORT` | `8080` | Port the HTTP server listens on |
| `GIN_MODE` | `debug` | Gin mode: `debug`, `release`, or `test` |
| `DB_DRIVER` | `sqlite` | Database driver: `sqlite` or `postgres` |
| `DB_DSN` | `app.db` | SQLite file path or PostgreSQL connection string |
| `JWT_SECRET` | `dev-insecure-secret-change-in-production` | Secret key for signing JWTs (must not be empty; use a strong random secret in production) |
| `JWT_EXPIRATION_HOURS` | `24` | Token lifetime in hours (must be a positive integer) |

---

## API Endpoints & Examples

All responses use the standardized envelope from `pkg/response/response.go`:

```json
// Success
{
  "success": true,
  "message": "Human-readable status message",
  "data": { ... }
}

// Error
{
  "success": false,
  "error": {
    "code": "MACHINE_READABLE_CODE",
    "message": "Human-readable error message",
    "details": [ ... ]
  }
}
```

### Health Check

| Method | Path | Auth Required | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/healthz` | No | Returns `200 OK` with `{"status": "healthy"}` |

### Authentication (Public)

| Method | Path | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Register a user (`email` max 255, `password` 8–72 chars) | `201 Created` |
| `POST` | `/api/v1/auth/login` | Log in and receive a Bearer JWT | `200 OK` |

**Register Example:**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "alice@example.com", "password": "securepassword123"}'
```

Response (`201 Created`):

```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "email": "alice@example.com"
  }
}
```

**Login Example:**

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "alice@example.com", "password": "securepassword123"}'
```

Response (`200 OK`):

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "access_token": "<your-jwt-token>",
    "token_type": "Bearer",
    "expires_in": 86400,
    "user": {
      "id": 1,
      "email": "alice@example.com"
    }
  }
}
```

### Data CRUD (Protected — Requires `Authorization: Bearer <access_token>`)

| Method | Path | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/data` | Bulk create records (`data1` is required on each item) | `201 Created` |
| `GET` | `/api/v1/data` | List all `Data` records (ordered by `id ASC`) | `200 OK` |
| `GET` | `/api/v1/data/:id` | Get a single `Data` record by positive integer ID | `200 OK` |
| `PUT` | `/api/v1/data` | Atomically bulk update records by ID | `200 OK` |
| `DELETE` | `/api/v1/data` | Bulk delete records by IDs | `200 OK` |

**Bulk Create:**

```bash
curl -X POST http://localhost:8080/api/v1/data \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -d '[
    {"data1": "a1", "data2": "a2", "data3": "a3"},
    {"data1": "b1", "data2": "b2", "data3": "b3"}
  ]'
```

**Bulk Update (Atomic — rolls back all changes if any ID is missing):**

```bash
curl -X PUT http://localhost:8080/api/v1/data \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -d '[
    {"id": 1, "data1": "a1-updated", "data2": "a2-updated", "data3": "a3-updated"}
  ]'
```

**Bulk Delete:**

```bash
curl -X DELETE http://localhost:8080/api/v1/data \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -d '{"ids": [1, 2]}'
```

Response (`200 OK`):

```json
{
  "success": true,
  "message": "Data records deleted successfully",
  "data": {
    "deleted_count": 2
  }
}
```

---

## Running Tests

The integration test suite in `test/router_test.go` exercises the full stack against an isolated in-memory SQLite database:

```bash
go test -v ./...
```

It covers payload validation (`400`), registration (`201`), password non-leakage, duplicate email (`409`), login (`200` / `401`), JWT middleware (`401`), bulk create, list, get by ID (`200` / `404` / `400`), transactional rollback on bulk update (`404`), and bulk delete (`deleted_count`).

---

## How to Add a New Feature

When adding a new resource (for example, `Product`), work **bottom-up** through the 3 layers:

1. **Model (`internal/model/`)**: Create `product.go` with GORM tags and register `&model.Product{}` in `internal/database/database.go` (`AutoMigrate`).
2. **DTO (`internal/dto/`)**: Create `product_dto.go` with request/response structs and validation `binding` tags.
3. **Repository (`internal/repository/`)**: Create `product_repository.go` defining `ProductRepository` interface and its GORM implementation (`NewProductRepository(db)`).
4. **Service (`internal/service/`)**: Create `product_service.go` defining `ProductService` interface and business logic (`NewProductService(productRepo)`). Add any new sentinel errors in `internal/service/errors.go`.
5. **Controller (`internal/controller/`)**: Create `product_controller.go` defining `ProductController` interface and Gin handlers (`NewProductController(productSvc)`).
6. **Wiring (`internal/router/router.go` & `cmd/api/main.go`)**: Register routes in `router.go` and instantiate/connect the repository, service, and controller in `main.go`.
7. **Tests (`test/router_test.go`)**: Add end-to-end test cases and run `go test -v ./...`.
