# Code Pattern Lab (`code-pattern`)

Welcome to **code-pattern**! This repository is a hands-on playground for **experimenting with and comparing software architecture and code patterns**.

To make comparisons fair and easy to learn from, each experiment implements the **same application specification** (a REST API with JWT authentication and bulk CRUD operations) using a different architectural pattern, isolated in its own self-contained folder.

---

## Why This Repository Exists

Reading about architecture patterns in theory is helpful, but seeing the **same feature** written in two (or more) different patterns side by side makes the trade-offs immediately obvious:

- How much boilerplate does a pattern add?
- Where does business logic live?
- How easy is it to test, onboard a junior engineer, or swap out a database/framework?

Each folder includes:
- **`PROMPT.md`** — The specification used to build the experiment.
- **`README.md`** — A junior-friendly walkthrough of the pattern, folder structure, request flow, and API usage.
- **`AGENTS.md`** — Strict architectural rules and conventions for AI coding agents working in that folder.

---

## Current Experiments

| Folder | Pattern | Tech Stack | Best For | Docs |
| :--- | :--- | :--- | :--- | :--- |
| [`clean-code/`](./clean-code/) | **Clean Architecture** (4 layers) | Go, Gin, GORM | Larger apps, complex business rules, framework/DB independence | [README](./clean-code/README.md) · [AGENTS](./clean-code/AGENTS.md) |
| [`service-repository-controller/`](./service-repository-controller/) | **Controller -> Service -> Repository** (3 layers) | Go, Gin, GORM | Standard CRUD APIs, fast onboarding, lower boilerplate | [README](./service-repository-controller/README.md) · [AGENTS](./service-repository-controller/AGENTS.md) |

---

## Side-by-Side Comparison

Both current experiments implement the same core features:
- User registration (`bcrypt` password hashing) & login (HS256 JWT)
- JWT authentication middleware
- Bulk Create, Read All, Read by ID, Atomic Transactional Bulk Update, and Bulk Delete for `Data`
- SQLite by default (zero setup) or PostgreSQL via environment variables

| Aspect | `clean-code` (Clean Architecture) | `service-repository-controller` (3-Layer) |
| :--- | :--- | :--- |
| **Layers** | 4 layers: `domain` <- `usecase` <- `adapter` <- `infrastructure` | 3 layers: `controller` -> `service` -> `repository` |
| **Where Interfaces Live** | Centralized in `internal/domain/interfaces.go` | Defined inside each layer (`controller`, `service`, `repository`) |
| **Data Structs** | 3 separate sets: Domain Entities, GORM Models, and HTTP DTOs | 2 sets: GORM Models (`internal/model`) and HTTP DTOs (`internal/dto`) |
| **Auth / Crypto (`bcrypt`, `jwt`)** | Abstracted behind `domain.PasswordHasher` & `domain.TokenProvider`; implemented in `internal/infrastructure/security` | Used directly inside `internal/service/auth_service.go` |
| **Error Handling** | Domain sentinel errors mapped centrally in `internal/adapter/http/response` | Repository errors -> Service errors -> HTTP status codes in each Controller |
| **Boilerplate** | More files & mapping functions, stricter isolation | Less boilerplate, easier to trace quickly |

### Which Pattern Should I Pick?

- Start with **`service-repository-controller`** if you are building a typical CRUD API, want to move quickly, and prefer a simple, widely recognized layout.
- Choose **`clean-code`** when business rules are complex, you want core logic 100% decoupled from frameworks and ORMs, or you expect multiple delivery channels (HTTP, gRPC, CLI, message queues).

---

## Running an Experiment

Each experiment folder is completely independent (with its own `go.mod`, `.env.example`, and tests). Always `cd` into the folder you want to run or test:

```bash
# Clean Architecture experiment
cd clean-code
go test -v ./...
go run ./cmd/api
```

```bash
# Service-Repository-Controller experiment
cd service-repository-controller
go test -v ./...
go run ./cmd/api
```

---

## Adding a New Code Pattern Experiment

Want to try another pattern (for example, Hexagonal / Ports & Adapters, Vertical Slice Architecture, CQRS, or Modular Monolith)?

1. Create a new top-level folder named after the pattern (e.g., `hexagonal/` or `vertical-slice/`).
2. Initialize it as its own independent module/project so it stays isolated from other experiments.
3. Implement the same core specification (auth + bulk `Data` CRUD) so comparisons remain apples-to-apples.
4. Add a `PROMPT.md`, a junior-friendly `README.md`, and an `AGENTS.md` inside the new folder.
5. Add the new experiment to the **Current Experiments** table in this root `README.md` and to the root `AGENTS.md`.
