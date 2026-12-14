# AGENTS.md — `service-repository-controller`

Guidelines and architectural invariants for AI coding agents working in the `service-repository-controller` Go module.

## Project Overview

- **Module:** `service-repository-controller` (`go.mod`)
- **Stack:** Go, Gin (`github.com/gin-gonic/gin`), GORM (`gorm.io/gorm`), SQLite (`github.com/glebarez/sqlite`), PostgreSQL (`gorm.io/driver/postgres`), JWT (`github.com/golang-jwt/jwt/v5`), Bcrypt (`golang.org/x/crypto/bcrypt`).
- **Architecture:** Strict 3-layer **Controller -> Service -> Repository** architecture with constructor-based dependency injection returning interfaces.

## Commands

Run all commands from inside `service-repository-controller/`:

- **Run server:** `go run ./cmd/api`
- **Run tests:** `go test -v ./...`
- **Vet / compile check:** `go vet ./...` and `go build ./...`

## Strict Architectural Rules

Maintain strict one-way dataflow (`Controller -> Service -> Repository`):

1. **Controller Layer (`internal/controller/`)**
   - Defines `AuthController` and `DataController` interfaces with `New*Controller(...)` constructors.
   - Handles HTTP request parsing, Gin `binding` validation, path parameter parsing, HTTP status codes, and `pkg/response` JSON formatting.
   - **FORBIDDEN:** Calling `internal/repository` or GORM directly, or embedding business logic (hashing, JWT signing, email normalization). Must ONLY call `internal/service` interfaces.

2. **Service Layer (`internal/service/`)**
   - Defines `AuthService` and `DataService` interfaces with `New*Service(...)` constructors.
   - Owns all business logic: email normalization, password hashing/comparison (`bcrypt.DefaultCost`), HS256 JWT generation/validation (`github.com/golang-jwt/jwt/v5`), DTO-to-model mapping, and translating repository errors into service sentinel errors (`internal/service/errors.go`).
   - **FORBIDDEN:** Importing Gin (`github.com/gin-gonic/gin`), HTTP status codes, or `gorm.io/gorm`. Must ONLY call `internal/repository` interfaces.

3. **Repository Layer (`internal/repository/`)**
   - Defines `UserRepository` and `DataRepository` interfaces with `New*Repository(db *gorm.DB)` constructors.
   - Encapsulates all GORM queries and transactions.
   - Translates GORM / database errors into repository sentinel errors (`repository.ErrNotFound`, `repository.ErrDuplicateKey`).
   - **FORBIDDEN:** Business logic, DTOs, or HTTP/Gin concerns.

4. **Models & DTOs (`internal/model/`, `internal/dto/`)**
   - `internal/model/`: GORM persistence structs (`User`, `Data`). Keep `Password` tagged with `json:"-"`.
   - `internal/dto/`: Request/response structs with `binding` validation tags and `New*Response` mappers. Never bind HTTP JSON directly into `internal/model` structs.

5. **Supporting Packages**
   - `internal/middleware/jwt_middleware.go`: Depends on a minimal `TokenValidator` interface (`ValidateToken(string) (uint, error)`), implemented by `service.AuthService`. Sets authenticated user ID under `middleware.ContextUserIDKey` (`"userID"`).
   - `pkg/response/response.go`: Standardized `APIResponse` envelope (`success`, `message`, `data`, `error{code, message, details}`). Always use `response.Success`, `response.Error`, or `response.AbortWithError`.
   - `internal/config/`, `internal/database/`, `internal/router/`, `cmd/api/main.go`: Configuration, GORM setup (`TranslateError: true`), route registration (`/healthz`, `/api/v1/auth/*`, `/api/v1/data/*`), wiring, and graceful shutdown (including closing `sqlDB`).

## Coding Conventions

- **Context propagation:** Pass `c.Request.Context()` from controller -> service -> repository (`r.db.WithContext(ctx)`).
- **Top-level JSON array validation:** Use wrapper structs in `internal/dto/data_dto.go` (`BulkCreateDataValidation`, `BulkUpdateDataValidation`) with `binding.Validator.ValidateStruct(...)` so Gin validates `required,min=1,dive` on slice payloads.
- **Validation error formatting:** Use `formatValidationErrors(err)` in `internal/controller/validation.go` for consistent `400 Bad Request` field error details.
- **Atomic bulk updates:** `DataRepository.BulkUpdate` MUST execute inside `r.db.WithContext(ctx).Transaction(...)` using `Updates(map[string]interface{}{...})` (so zero-value empty strings are persisted) and return `repository.ErrNotFound` when `result.RowsAffected == 0` to trigger a full rollback.
- **Password length cap:** `dto.RegisterRequest` enforces `min=8,max=72` to respect bcrypt's 72-byte limit.
- **Error codes:** Use consistent uppercase machine-readable error codes in `response.Error` / `response.AbortWithError` (e.g., `VALIDATION_ERROR`, `UNAUTHORIZED`, `INVALID_CREDENTIALS`, `EMAIL_CONFLICT`, `NOT_FOUND`, `INVALID_ID`, `INTERNAL_ERROR`).

## Verification Checklist

Before completing any change:

1. Confirm Controllers only call Services, Services only call Repositories, and Repositories contain only GORM persistence logic.
2. Ensure new GORM models are registered in `internal/database/database.go` (`AutoMigrate`).
3. Update or add end-to-end tests in `test/router_test.go` using in-memory SQLite.
4. Run `go vet ./...` and `go test -v ./...` from `service-repository-controller/` and confirm all tests pass.
