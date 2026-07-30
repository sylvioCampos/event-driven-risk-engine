# Roadmap

This roadmap is intentionally public-safe and company-agnostic. It describes engineering milestones for a portfolio-quality event-driven risk engine in Go.

## Milestone 1: Foundation

Establish a clean, testable repository with the first working risk engine.

- Go module and project structure
- README, license, contributing, security policy, changelog
- CI for format, vet, race-enabled tests, and vulnerability scanning
- composable policy engine
- synthetic CLI demo

## Milestone 2: Event Ingestion

Introduce realistic event delivery boundaries without coupling the domain core to a specific vendor.

- event envelope and schema versioning
- HTTP ingestion adapter
- in-memory event bus for local development
- idempotency keys and duplicate detection
- structured error handling

## Milestone 3: Risk Policy Library

Grow the engine into a richer policy playground.

- exposure limit policy
- restricted instrument policy
- price drift policy
- concentration policy
- policy configuration loading
- policy test fixtures

## Milestone 4: Observability and Operations

Make runtime behavior visible and operable.

- structured logs
- Prometheus metrics
- OpenTelemetry traces
- health and readiness endpoints
- graceful shutdown

## Milestone 5: Persistence and Replay

Add durable event and decision history for auditability and deterministic replay.

- append-only event store interface
- local SQLite implementation
- decision journal
- replay CLI
- deterministic replay tests

## Milestone 6: Release Readiness

Prepare the repository for broader public use.

- example docker image
- release workflow
- versioned CLI artifacts
- benchmark report
- architecture decision records
