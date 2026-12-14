Act as a Senior Backend Engineer specializing in Go. Build a clean, idiomatic, production-ready REST API using **Gin (`github.com/gin-gonic/gin`)** and **GORM (`gorm.io/gorm`)** with PostgreSQL (or SQLite for easy local testing—configure via environment variables), strictly structured around **Clean Architecture**.

### 1. Clean Architecture & Strict Dependency Rule
Implement a 4-layer Clean Architecture (**Entities -> Use Cases -> Interface Adapters -> Frameworks & Drivers**) enforcing the **Dependency Rule**: source code dependencies must *only* point inwards. Outer layers depend on inner layers; inner layers must never import or know about outer layers.

- **Entities / Domain Layer (`internal/domain`):**
  - Pure Go business structs (`User`, `Data`), domain-specific sentinel errors (`ErrNotFound`, `ErrDuplicateEmail`, `ErrInvalidCredentials`), and core interfaces (`UserRepository`, `DataRepository`, `UserUseCase`, `DataUseCase`, `PasswordHasher`, `TokenProvider`).
  - **Strict Isolation:** Zero imports from Gin, GORM, `bcrypt`, `jwt`, or any external framework/driver.
- **Use Cases / Application Layer (`internal/usecase`):**
  - Implements the domain use case interfaces (`UserUseCase`, `DataUseCase`) containing all application business rules, validation orchestration, password hashing abstractions, and token generation abstractions.
  - Depends *only* on `internal/domain` interfaces and entities. Must *not* import GORM, Gin, or concrete infrastructure packages.
- **Interface Adapters Layer (`internal/adapter`):**
  - **HTTP Delivery (`internal/adapter/http`):** Gin handlers, request/response DTOs (`binding` tags), HTTP status mapping, and domain error-to-HTTP error translation. Calls *only* `domain.*UseCase` interfaces.
  - **Persistence (`internal/adapter/repository`):** GORM models (separate from domain entities, with explicit `toDomain()` / `fromDomain()` mappers), database queries, and atomic transactions. Implements `domain.*Repository` interfaces. Must *not* contain business logic or HTTP concerns.
- **Frameworks & Drivers / Infrastructure Layer (`internal/infrastructure`):**
  - Concrete implementations of infrastructure interfaces (`BcryptHasher` implementing `domain.PasswordHasher`, `JWTProvider` implementing `domain.TokenProvider`), database connection/auto-migration setup, and Gin router/middleware wiring.

### 2. Domain Entities & Database Schemas
Define pure domain entities in `internal/domain` and corresponding GORM persistence models in `internal/adapter/repository` matching these exact schemas:
1. **`User`**
   - `ID`: `uint` (Primary Key, auto-increment)
   - `Email`: `string` (Unique, not null)
   - `Password`: `string` (Not null, excluded from JSON serialization via `json:"-"`)
2. **`Data`**
   - `ID`: `uint` (Primary Key, auto-increment)
   - `Data1`: `string`
   - `Data2`: `string`
   - `Data3`: `string`

### 3. Required Endpoints & Functionality
1. **Authentication (Public Routes):**
   - `POST /api/v1/auth/register`: Accepts `email` and `password`. Validates email format and password length, hashes the password via `domain.PasswordHasher` (`bcrypt.DefaultCost`), persists the user, and returns `201 Created`. Translate duplicate email domain errors (`domain.ErrDuplicateEmail`) into `409 Conflict`.
   - `POST /api/v1/auth/login`: Accepts `email` and `password`. Verifies credentials against the stored hash and returns a signed JWT token (`200 OK`) via `domain.TokenProvider`, or translates `domain.ErrInvalidCredentials` into `401 Unauthorized`.

2. **JWT Auth Middleware (`internal/adapter/http/middleware`):**
   - Extract and validate the `Bearer <token>` from the `Authorization` header using `domain.TokenProvider`.
   - Inject the authenticated `user_id` into the Gin context (`c.Set("userID", ...)`).
   - Abort with `401 Unauthorized` if missing, malformed, or expired.

3. **Data CRUD (Protected Routes - requires JWT Middleware):**
   - `POST /api/v1/data` (**Bulk Create**): Accepts a JSON array of `Data` items (`[]CreateDataRequest`). Validates that the slice is non-empty (`binding:"required,min=1,dive"`), maps DTOs to `[]domain.Data`, inserts all records in a single batch (`db.Create(&records)`), and returns `201 Created` with the created records.
   - `GET /api/v1/data`: Retrieve all `Data` records.
   - `GET /api/v1/data/:id`: Retrieve a single `Data` record strictly by ID (`404 Not Found` if `domain.ErrNotFound`).
   - `PUT /api/v1/data` (**Bulk Update by ID**): Accepts a JSON array of update objects (`[]UpdateDataRequest` with `binding:"required,min=1,dive"`), where each object strictly requires `id` (`binding:"required"`) along with `data1`, `data2`, and `data3`. Execute the updates atomically inside a GORM database transaction (`db.Transaction(...)`), updating each record strictly by primary key ID (`db.Model(&DataModel{}).Where("id = ?", item.ID).Updates(...)`). If any target ID does not exist, roll back the transaction, return `domain.ErrNotFound`, and respond with `404 Not Found`; otherwise return `200 OK` with the updated records.
   - `DELETE /api/v1/data` (**Bulk Delete by IDs**): Accepts a JSON payload containing a slice of target IDs (e.g., `{"ids": [1, 2, 3]}` with `binding:"required,min=1"`). Deletes matching records strictly by primary key (`db.Delete(&DataModel{}, ids)`), and returns `200 OK` along with the count of deleted rows (`RowsAffected`).

### 4. Deliverables & Code Standards
- Provide a clear Clean Architecture directory tree first.
- Enforce strict separation between Domain Entities (`internal/domain`), GORM Models (`internal/adapter/repository`), and HTTP DTOs (`internal/adapter/http/dto`).
- Implement a centralized domain-error-to-HTTP-status mapper and standardized JSON error/success response helpers.
- Include `cmd/api/main.go` acting as the Composition Root—instantiating infrastructure drivers, repositories, use cases, HTTP handlers, database auto-migration, and Gin routes cleanly via dependency injection.
- Provide complete, runnable, non-truncated code for every file.