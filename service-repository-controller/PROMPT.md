Act as a Senior Backend Engineer specializing in Go. Build a clean, idiomatic, production-ready REST API using **Gin (`github.com/gin-gonic/gin`)** and **GORM (`gorm.io/gorm`)** with PostgreSQL (or SQLite for easy local testing—configure via environment variables).

### 1. Architecture & Strict Dataflow
Implement a strict 3-layer **Controller -> Service -> Repository** architecture using dependency injection (constructor functions returning interfaces):
- **Controller Layer (`internal/controller`):** Handles HTTP request parsing, input validation (`binding` tags), HTTP status codes, and JSON responses. Must *only* call the Service layer.
- **Service Layer (`internal/service`):** Contains all business logic, password hashing (`golang.org/x/crypto/bcrypt`), and JWT generation/validation (`github.com/golang-jwt/jwt/v5`). Must *only* call the Repository layer.
- **Repository Layer (`internal/repository`):** Encapsulates all GORM database queries and transactions. Must *not* contain business logic or HTTP concerns.

### 2. Database Models (`internal/model`)
Define GORM structs matching these exact schemas:
1. **`User`**
   - `ID`: uint (Primary Key, auto-increment)
   - `Email`: string (Unique, not null)
   - `Password`: string (Not null, excluded from JSON serialization via `json:"-"`)
2. **`Data`**
   - `ID`: uint (Primary Key, auto-increment)
   - `Data1`: string
   - `Data2`: string
   - `Data3`: string

### 3. Required Endpoints & Functionality
1. **Authentication (Public Routes):**
   - `POST /api/v1/auth/register`: Accepts `email` and `password`. Validates email format and password length, hashes the password using `bcrypt.DefaultCost`, saves the user, and returns `201 Created`. Handle duplicate email errors gracefully (`409 Conflict`).
   - `POST /api/v1/auth/login`: Accepts `email` and `password`. Verifies credentials against the bcrypt hash and returns a signed JWT token (`200 OK`) or `401 Unauthorized`.

2. **JWT Middleware (`internal/middleware`):**
   - Extract and validate the `Bearer <token>` from the `Authorization` header.
   - Inject the authenticated `user_id` into the Gin context (`c.Set("userID", ...)`).
   - Abort with `401 Unauthorized` if missing, malformed, or expired.

3. **Data CRUD (Protected Routes - requires JWT Middleware):**
   - `POST /api/v1/data` (**Bulk Create**): Accepts a JSON array of `Data` items (`[]CreateDataRequest`). Validates that the slice is non-empty (`binding:"required,min=1,dive"`), inserts all records in a single batch using GORM (`db.Create(&records)`), and returns `201 Created` with the created records.
   - `GET /api/v1/data`: Retrieve all `Data` records.
   - `GET /api/v1/data/:id`: Retrieve a single `Data` record strictly by ID (`404 Not Found` if missing).
   - `PUT /api/v1/data` (**Bulk Update by ID**): Accepts a JSON array of update objects (`[]UpdateDataRequest` with `binding:"required,min=1,dive"`), where each object strictly requires `id` (`binding:"required"`) along with `data1`, `data2`, and `data3`. Execute the updates atomically inside a GORM database transaction (`db.Transaction(...)`), updating each record strictly by primary key ID (`db.Model(&model.Data{}).Where("id = ?", item.ID).Updates(...)`). If any target ID does not exist, roll back the transaction and return `404 Not Found`; otherwise return `200 OK` with the updated records.
   - `DELETE /api/v1/data` (**Bulk Delete by IDs**): Accepts a JSON payload containing a slice of target IDs (e.g., `{"ids": [1, 2, 3]}` with `binding:"required,min=1"`). Deletes matching records strictly by primary key (`db.Delete(&model.Data{}, ids)`), and returns `200 OK` along with the count of deleted rows (`RowsAffected`).

### 4. Deliverables & Code Standards
- Provide a clear directory tree first.
- Use DTOs (Data Transfer Objects) for request payloads and responses rather than exposing GORM models directly to HTTP bindings.
- Implement standardized JSON error and success response helpers.
- Include `cmd/api/main.go` wiring all repositories, services, controllers, database auto-migration, and Gin routes together cleanly.
- Provide complete, runnable, non-truncated code for every file.