# AGENTS.md — `code-pattern`

Root instructions for AI coding agents working in this repository.

## Purpose

This repository is a sandbox for **experimenting with and comparing software architecture and code patterns**. Each top-level folder is a self-contained experiment implementing the same REST API specification in a different architectural style.

## Repository Structure

Current experiments (each is an independent Go module):

1. `clean-code/` — 4-layer Clean Architecture (`domain` <- `usecase` <- `adapter` <- `infrastructure`). See `clean-code/AGENTS.md`.
2. `service-repository-controller/` — 3-layer `Controller -> Service -> Repository` architecture. See `service-repository-controller/AGENTS.md`.

## Global Rules

- **Isolated experiments:** Each pattern folder is self-contained (e.g., its own `go.mod`—there is no root `go.mod` or `go.work`). Always run `go test`, `go vet`, `go build`, or `go run` from inside the target experiment folder.
- **Respect each folder's architecture:** Read the target folder's `AGENTS.md` before making changes. Never mix patterns or conventions across experiments (for example, do not introduce GORM imports into `clean-code/internal/usecase`, and do not add unnecessary domain-entity layers to `service-repository-controller`).
- **Adding new experiments:** When creating a new pattern folder, keep it self-contained, include a junior-friendly `README.md` and an `AGENTS.md`, and register it in both the root `README.md` and this `AGENTS.md`.
- **Keep docs in sync:** If you add endpoints, environment variables, or models to an experiment, update that folder's `README.md` and `AGENTS.md`.
