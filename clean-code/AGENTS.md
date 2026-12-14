# AGENTS.md — `clean-code`

Guidelines and architectural invariants for AI coding agents working in the `clean-code` Go module.

## Project Overview

- **Module:** `clean-code` (`go.mod`)
- **Stack:** Go, Gin (`github.com/gin-gonic/gin`), GORM (`gorm.io/gorm`), SQLite (`github.com/glebarez/sqlite`), PostgreSQL (`gorm.io/driver/postgres`), JWT (`github.com/golang-jwt/jwt/v5`), Bcrypt (`golang.org/x/crypto/bcrypt`).
- **Architecture:** Strict 4-layer **Clean Architecture** (`domain` <- `usecase` <- `adapter` <- `infrastructure` + `cmd/api`).

## Commands

Run all commands from inside `clean-code/`:

- **Run server:** `go run ./cmd/api`
- **Run tests:** `go test -v ./...`
- **Vet / compile check:** `go vet ./...` and `go build ./...`

## Strict Architectural Rules (Dependency Rule)

Dependencies MUST only point inward. Violating these import boundaries is forbidden:

1. **Domain Layer (`internal/domain/`)**
   - Contains pure Go entities (`User`, `Data`), sentinel errors (`ErrNotFound`, `ErrDuplicateEmail`, `ErrInvalidCredentials`, `ErrInvalidInput`, `ErrInvalidToken`), and interfaces (`UserRepository`, `DataRepository`, `UserUseCase`, `DataUseCase`, `PasswordHasher`, `TokenProvider`).
   - **FORBIDDEN:** Importing Gin, GORM, `bcrypt`, `jwt`, or any other package inside `internal/`. Only Go standard library imports are allowed.
   - Do not add `gorm:` or `binding:` struct tags to domain entities.

2. **Use Case Layer (`internal/usecase/`)**
   - Implements `domain.*UseCase` interfaces.
   - **ALLOWED IMPORTS:** Go standard library and `clean-code/internal/domain` ONLY.
   - **FORBIDDEN:** Importing Gin, GORM, `internal/adapter/...`, `internal/infrastructure/...`, `bcrypt`, or `jwt`. Use `domain.PasswordHasher` and `domain.TokenProvider` abstractions instead.

3. **Interface Adapters Layer (`internal/adapter/`)**
   - **HTTP (`internal/adapter/http/`):**
     - `dto/`: Request/response structs with `json` and `binding` tags, plus explicit mapper functions to/from `domain.*` entities. Never expose `domain.User.Password`.
     - `handler/`: Calls ONLY `domain.*UseCase` interfaces. Never calls repositories or GORM directly.
     - `middleware/`: Depends on `domain.TokenProvider` (not concrete `security.JWTProvider`). Sets authenticated user ID under `middleware.UserIDContextKey` (`"userID"`).
     - `response/`: Standardized `APIResponse` envelope (`success`, `data`, `error`) and centralized `MapDomainError` / `HandleError` mapping domain sentinel errors to HTTP status codes.
   - **Persistence (`internal/adapter/repository/`):**
     - Defines GORM-specific models (`UserModel`, `DataModel`) in `models.go` with explicit `toDomain()` and `fromDomain*()` mappers. Never pass `domain.*` structs directly to GORM.
     - Translates GORM / driver errors into domain sentinel errors (`gorm.ErrRecordNotFound` -> `domain.ErrNotFound`, unique constraint errors -> `domain.ErrDuplicateEmail`).
     - Must NOT contain business logic or HTTP concerns.

4. **Frameworks & Drivers (`internal/infrastructure/` & `cmd/api/main.go`)**
   - `config/`: Loads `.env` (optional) and validates env vars (`JWT_SECRET` >= 16 chars, `JWT_EXPIRATION_HOURS` > 0).
   - `database/`: Opens SQLite or PostgreSQL connection and runs `AutoMigrate` on `repository.*Model` structs.
   - `security/`: Concrete `BcryptHasher` (`domain.PasswordHasher`) and `JWTProvider` (`domain.TokenProvider`).
   - `router/`: Configures Gin engine, `/health`, public `/api/v1/auth/*`, and JWT-protected `/api/v1/data/*`.
   - `cmd/api/main.go`: Composition Root—instantiates and wires all dependencies via constructor injection and handles graceful shutdown.

## Coding Conventions

- **Context propagation:** Always pass `c.Request.Context()` from handlers -> use cases -> repositories (`r.db.WithContext(ctx)`).
- **Email handling:** Normalize emails (`strings.TrimSpace(strings.ToLower(...))`) in `usecase`.
- **Top-level JSON array validation:** Gin's `ShouldBindJSON` does not enforce slice-level `required,min=1,dive` on a bare slice. Keep using a validation wrapper struct with `binding.Validator.ValidateStruct(...)` (see `bulkCreateValidationWrapper` and `bulkUpdateValidationWrapper` in `internal/adapter/http/handler/data_handler.go`).
- **Atomic bulk updates:** `BulkUpdate` MUST execute inside `r.db.WithContext(ctx).Transaction(...)` using `Updates(map[string]any{...})` (so empty strings are written) and return `domain.ErrNotFound` if `res.RowsAffected == 0` to roll back the entire batch.
- **Error mapping:** Add any new domain sentinel errors to `internal/domain/errors.go` and map them centrally in `internal/adapter/http/response/response.go` (`MapDomainError`).

## Verification Checklist

Before completing any change:

1. Verify `internal/domain` has zero non-stdlib imports and `internal/usecase` only imports stdlib + `clean-code/internal/domain`.
2. Ensure new GORM models are added to `database.AutoMigrate`.
3. Update or add end-to-end tests in `test/api_test.go` using in-memory SQLite.
4. Run `go vet ./...` and `go test -v ./...` from `clean-code/` and confirm all tests pass.
