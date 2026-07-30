# Roadmap

This roadmap is intentionally public-safe and company-agnostic. It describes engineering milestones for a portfolio-quality event-driven risk engine in Go.

## Milestone 1: Foundation

Establish a clean, testable repository with the first working risk engine.

- Go module and project structure
- README, license, contributing, security policy, changelog
- CI for format, vet, race-enabled tests, and vulnerability scanning
- composable policy engine
- notional, quantity, exposure, concentration, price-collar, position-limit, restricted-instrument, and kill-switch policies
- synthetic CLI demo

## Milestone 2: Event Ingestion

Introduce realistic event delivery boundaries without coupling the domain core to a specific vendor.

- event envelope and schema versioning
- HTTP ingestion adapter
- in-memory event bus for local development
- idempotency keys and duplicate detection
- structured error handling
- terminal business rejection vs retryable delivery failure semantics

## Milestone 3: Risk Policy Library

Grow the engine into a richer policy playground.

- financial limit policy
- quantity limit policy
- exposure by asset policy
- exposure by account policy
- restricted instrument policy
- price collar policy
- long and short position limit policy
- kill switch policy
- concentration policy
- policy configuration loading
- policy test fixtures

## Milestone 4: Real-Time Limits and State

Introduce runtime state changes without coupling the core engine to a specific vendor or broker.

- real-time limit update events
- account and asset limit snapshots
- kill-switch activation and deactivation events
- state versioning for deterministic decisions
- snapshot-plus-delta recovery tests

## Milestone 5: Observability and Operations

Make runtime behavior visible and operable.

- structured logs
- Prometheus metrics
- OpenTelemetry traces
- health and readiness endpoints
- graceful shutdown

## Milestone 6: Persistence, Replay, and Snapshots

Add durable event and decision history for auditability and deterministic replay.

- append-only event store interface
- local SQLite implementation
- decision journal
- state snapshots
- replay CLI
- deterministic replay tests

## Milestone 7: Release Readiness

Prepare the repository for broader public use.

- example docker image
- release workflow
- versioned CLI artifacts
- benchmark report
- architecture decision records
