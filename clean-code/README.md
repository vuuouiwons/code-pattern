# Clean Architecture REST API (Go + Gin + GORM)

Welcome! This project is a production-style REST API built with **Go**, **Gin** (web framework), and **GORM** (ORM for databases), structured using **Clean Architecture**.

If you are new to Clean Architecture, don't worry—this guide explains *what* each folder does, *why* it is organized this way, and *how* a request travels through the code from start to finish.

---

## Table of Contents

1. [What Does This App Do?](#what-does-this-app-do)
2. [Understanding Clean Architecture (Junior-Friendly Guide)](#understanding-clean-architecture-junior-friendly-guide)
3. [Project Folder Structure](#project-folder-structure)
4. [Request Walkthrough: Tracing a Request Step by Step](#request-walkthrough-tracing-a-request-step-by-step)
5. [Quick Start (Run Locally)](#quick-start-run-locally)
6. [Environment Variables](#environment-variables)
7. [API Endpoints & Examples](#api-endpoints--examples)
8. [Running Tests](#running-tests)
9. [How to Add a New Feature](#how-to-add-a-new-feature)

---

## What Does This App Do?

This API manages two resources:

- **Users & Authentication**: Register a new account (passwords are securely hashed with `bcrypt`) and log in to receive a **JWT (JSON Web Token)**.
- **Data CRUD (Bulk Operations)**: Protected endpoints that require a valid JWT token to create multiple records at once, list all records, fetch a single record by ID, update multiple records atomically (all succeed or all roll back), and delete multiple records by ID.

By default, it runs with **SQLite** (a local file database, zero setup required), and can be switched to **PostgreSQL** via environment variables.

---

## Understanding Clean Architecture (Junior-Friendly Guide)

Imagine you are building a house. You don't want changing the paint color (your web framework) or replacing the plumbing (your database) to require tearing down the foundation (your business rules).

**Clean Architecture** solves this by splitting your app into **4 concentric layers**, following one golden rule called the **Dependency Rule**:

> **The Dependency Rule:** Outer layers can import and use inner layers, **never** the other way around. Inner layers know *nothing* about Gin, GORM, SQL, or HTTP.

```text
+-------------------------------------------------------------------+
|  4. Frameworks & Drivers  (internal/infrastructure, cmd/api)      |
|     Config, Database connection, Gin Router, Bcrypt, JWT          |
|  +-------------------------------------------------------------+  |
|  |  3. Interface Adapters  (internal/adapter)                  |  |
|  |     HTTP Handlers, DTOs, Middleware, GORM Repositories      |  |
|  |  +-------------------------------------------------------+  |  |
|  |  |  2. Use Cases  (internal/usecase)                     |  |  |
|  |  |     Business rules & workflows (Register, Login, ...) |  |  |
|  |  |  +-------------------------------------------------+  |  |  |
|  |  |  |  1. Domain / Entities  (internal/domain)        |  |  |  |
|  |  |  |     Pure Go structs, sentinel errors, interfaces|  |  |  |
|  |  |  +-------------------------------------------------+  |  |  |
|  |  +-------------------------------------------------------+  |  |
|  +-------------------------------------------------------------+  |
+-------------------------------------------------------------------+
             Dependencies ONLY point INWARD  -------->
```

### Why Are There Three Separate Structs for `Data`?

One of the first things junior engineers notice is that `Data` appears in three places:

1. **Domain Entity (`internal/domain/entities.go`)** — `domain.Data`: The pure business object. No GORM tags, no Gin validation tags.
2. **Database Model (`internal/adapter/repository/models.go`)** — `repository.DataModel`: Knows about database tables and columns (`gorm:"primaryKey;autoIncrement"`).
3. **HTTP DTO (`internal/adapter/http/dto/data_dto.go`)** — `CreateDataRequest`, `UpdateDataRequest`, `DataResponse`: Knows about JSON input validation (`binding:"required"`) and what fields are safe to send back over HTTP (for example, `UserResponse` omits the password!).

**Why bother?** Because if you change a database column or add a new JSON field, you only edit that one layer—your core business logic doesn't break.

### How Does an Inner Layer Talk to the Database Without Importing GORM?

Through **Go Interfaces** (Dependency Inversion):

1. `internal/domain/interfaces.go` defines *what* operations are needed (e.g., `DataRepository` interface).
2. `internal/usecase` calls methods on that interface—it doesn't care if the implementation uses PostgreSQL, SQLite, or an in-memory map.
3. `internal/adapter/repository` implements that interface using GORM.
4. `cmd/api/main.go` (called the **Composition Root**) creates the concrete pieces and plugs them together at startup.

---

## Project Folder Structure

```text
clean-code/
├── cmd/
│   └── api/
│       └── main.go                       # Entry point & Composition Root (wires all layers + graceful shutdown)
├── internal/
│   ├── domain/                           # LAYER 1: Pure business core (ZERO external imports)
│   │   ├── entities.go                   # Core structs: User, Data
│   │   ├── errors.go                     # Shared sentinel errors (ErrNotFound, ErrDuplicateEmail, etc.)
│   │   └── interfaces.go                 # Contracts: Repositories, UseCases, PasswordHasher, TokenProvider
│   ├── usecase/                          # LAYER 2: Application business rules (imports ONLY domain + stdlib)
│   │   ├── user_usecase.go               # Register & Login logic, email normalization, password rules
│   │   └── data_usecase.go               # Input guards & orchestration for Data CRUD
│   ├── adapter/                          # LAYER 3: Translates between external world and domain
│   │   ├── http/
│   │   │   ├── dto/                      # Request/response JSON shapes & mappers to/from domain entities
│   │   │   │   ├── auth_dto.go
│   │   │   │   └── data_dto.go
│   │   │   ├── handler/                  # Gin handlers: parse JSON, call UseCase, return HTTP responses
│   │   │   │   ├── auth_handler.go
│   │   │   │   └── data_handler.go
│   │   │   ├── middleware/
│   │   │   │   └── jwt_middleware.go     # Validates "Authorization: Bearer <token>" & sets userID in context
│   │   │   └── response/
│   │   │       └── response.go           # Standard JSON envelope & central domain-error-to-HTTP-status mapper
│   │   └── repository/                   # Persistence adapters implementing domain.*Repository via GORM
│   │       ├── models.go                 # GORM models (UserModel, DataModel) + toDomain/fromDomain mappers
│   │       ├── user_repository.go        # User DB queries & duplicate-key error translation
│   │       └── data_repository.go        # Data bulk create, read, atomic transactional bulk update, bulk delete
│   └── infrastructure/                   # LAYER 4: Concrete frameworks, drivers & setup
│       ├── config/
│       │   └── config.go                 # Loads & validates .env / environment variables
│       ├── database/
│       │   └── database.go               # Connects to SQLite or PostgreSQL & runs AutoMigrate
│       ├── router/
│       │   └── router.go                 # Sets up Gin engine, /health, /api/v1/auth, and protected /api/v1/data
│       └── security/
│           ├── bcrypt_hasher.go          # Implements domain.PasswordHasher with bcrypt
│           └── jwt_provider.go           # Implements domain.TokenProvider with HS256 JWTs
├── test/
│   └── api_test.go                       # End-to-end integration tests using in-memory SQLite
├── .env.example                          # Sample environment configuration
├── go.mod                                # Go module & dependencies
└── PROMPT.md                             # Original architecture specification
```

---

## Request Walkthrough: Tracing a Request Step by Step

Let's trace what happens when a client calls `PUT /api/v1/data` to bulk-update records:

1. **Router (`internal/infrastructure/router/router.go`)** matches `PUT /api/v1/data` and runs `middleware.JWTAuth` first.
2. **JWT Middleware (`internal/adapter/http/middleware/jwt_middleware.go`)** reads the `Authorization: Bearer <token>` header, asks `TokenProvider` (`JWTProvider`) to validate it, and stores `userID` in the Gin context. If invalid, it aborts immediately with `401 Unauthorized`.
3. **HTTP Handler (`internal/adapter/http/handler/data_handler.go`)** parses the JSON array into `[]dto.UpdateDataRequest`, validates that the array is non-empty and every item has an `id`, converts the DTOs into `[]domain.Data`, and calls `dataUseCase.BulkUpdate(...)`.
4. **Use Case (`internal/usecase/data_usecase.go`)** checks business rules (list is non-empty, all IDs > 0) and calls `dataRepo.BulkUpdate(...)`.
5. **Repository (`internal/adapter/repository/data_repository.go`)** opens a **GORM database transaction**:
   - Updates each record by `id`.
   - If *any* ID is not found (`RowsAffected == 0`), it returns `domain.ErrNotFound`, which automatically **rolls back the entire transaction** so no partial updates are saved!
6. **Response Mapper (`internal/adapter/http/response/response.go`)** translates any returned error (`domain.ErrNotFound` -> `404 Not Found`) or wraps the updated DTOs in a standardized `200 OK` JSON envelope.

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

The defaults use a local SQLite file (`app.db`), so you can run the server right away without installing a database.

### 2. Download dependencies and run

```bash
go mod download
go run ./cmd/api
```

You should see:

```text
server listening on :8080 (db=sqlite)
```

### 3. Verify it is running

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "success": true,
  "data": {
    "status": "ok"
  }
}
```

---

## Environment Variables

| Variable | Default | Description |
| :--- | :--- | :--- |
| `APP_PORT` | `8080` | Port the HTTP server listens on |
| `GIN_MODE` | `debug` | Gin mode: `debug`, `release`, or `test` |
| `DB_DRIVER` | `sqlite` | Database driver: `sqlite` (or `sqlite3`) or `postgres` (or `postgresql`) |
| `DB_DSN` | `app.db` | SQLite file path or PostgreSQL connection string |
| `JWT_SECRET` | `dev-secret-change-in-production-32chars` | Secret key for signing JWTs (**must be at least 16 characters**; use a strong secret in production) |
| `JWT_EXPIRATION_HOURS` | `24` | Token lifetime in hours (must be a positive integer) |

---

## API Endpoints & Examples

All responses follow a consistent JSON envelope:

```json
// Success
{
  "success": true,
  "data": { ... }
}

// Error
{
  "success": false,
  "error": {
    "message": "human-readable error message",
    "details": "..."
  }
}
```

### Health Check

| Method | Path | Auth Required | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | No | Returns `200 OK` with `{"status": "ok"}` |

### Authentication (Public)

| Method | Path | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Create a new user (`email` + `password` min 8 chars) | `201 Created` |
| `POST` | `/api/v1/auth/login` | Authenticate and receive a JWT token | `200 OK` |

**Register Example:**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "alice@example.com", "password": "strongpassword123"}'
```

Response (`201 Created`):

```json
{
  "success": true,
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
  -d '{"email": "alice@example.com", "password": "strongpassword123"}'
```

Response (`200 OK`):

```json
{
  "success": true,
  "data": {
    "token": "<your-jwt-token>",
    "user": {
      "id": 1,
      "email": "alice@example.com"
    }
  }
}
```

### Data CRUD (Protected — Requires `Authorization: Bearer <token>`)

| Method | Path | Description | Success Status |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/data` | Bulk create one or more `Data` records | `201 Created` |
| `GET` | `/api/v1/data` | List all `Data` records (ordered by `id ASC`) | `200 OK` |
| `GET` | `/api/v1/data/:id` | Get a single `Data` record by ID | `200 OK` |
| `PUT` | `/api/v1/data` | Atomically bulk update `Data` records by ID | `200 OK` |
| `DELETE` | `/api/v1/data` | Bulk delete `Data` records by IDs | `200 OK` |

**Bulk Create:**

```bash
curl -X POST http://localhost:8080/api/v1/data \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '[
    {"data1": "a1", "data2": "a2", "data3": "a3"},
    {"data1": "b1", "data2": "b2", "data3": "b3"}
  ]'
```

**Bulk Update (Atomic — rolls back all changes if any ID is missing):**

```bash
curl -X PUT http://localhost:8080/api/v1/data \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '[
    {"id": 1, "data1": "a1-updated", "data2": "a2-updated", "data3": "a3-updated"}
  ]'
```

**Bulk Delete:**

```bash
curl -X DELETE http://localhost:8080/api/v1/data \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <TOKEN>" \
  -d '{"ids": [1, 2]}'
```

Response (`200 OK`):

```json
{
  "success": true,
  "data": {
    "deleted_count": 2
  }
}
```

### Error Status Code Mapping

Domain errors are translated centrally in `internal/adapter/http/response/response.go`:

| Domain Error | HTTP Status |
| :--- | :--- |
| `domain.ErrInvalidInput` / Validation error | `400 Bad Request` |
| `domain.ErrInvalidCredentials` / `domain.ErrInvalidToken` | `401 Unauthorized` |
| `domain.ErrNotFound` | `404 Not Found` |
| `domain.ErrDuplicateEmail` | `409 Conflict` |
| Any unexpected error | `500 Internal Server Error` |

---

## Running Tests

The integration tests in `test/api_test.go` spin up the full router with an isolated in-memory SQLite database—no external database needed:

```bash
go test -v ./...
```

The test suite verifies registration, password non-leakage, duplicate email conflict (`409`), login, JWT middleware protection (`401`), bulk create, get all/by ID, transactional rollback on bulk update (`404`), and bulk delete.

---

## How to Add a New Feature

When adding a new resource (for example, `Product`), work **from the inside out**:

1. **Domain (`internal/domain/`)**: Add the `Product` struct to `entities.go`, any new sentinel errors to `errors.go`, and `ProductRepository` / `ProductUseCase` interfaces to `interfaces.go`.
2. **Use Case (`internal/usecase/`)**: Create `product_usecase.go` implementing `domain.ProductUseCase` using only `domain` interfaces.
3. **Repository (`internal/adapter/repository/`)**: Add `ProductModel` (with `toDomain()` / `fromDomainProduct()`) to `models.go`, create `product_repository.go`, and register `&repository.ProductModel{}` in `internal/infrastructure/database/database.go` (`AutoMigrate`).
4. **HTTP Adapter (`internal/adapter/http/`)**: Create DTOs in `dto/product_dto.go` and handlers in `handler/product_handler.go`.
5. **Wiring (`internal/infrastructure/router/router.go` & `cmd/api/main.go`)**: Register routes in `router.go` and wire the new repository, use case, and handler in `main.go`.
6. **Tests (`test/`)**: Add integration test cases in `test/api_test.go` and run `go test -v ./...`.
