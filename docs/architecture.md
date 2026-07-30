# Architecture

Event-Driven Risk Engine is designed around explicit domain events and deterministic policy evaluation.

## Design goals

- Keep risk decisions explainable.
- Keep policy logic isolated and unit-testable.
- Prefer simple interfaces before adding infrastructure.
- Make asynchronous delivery an outer concern, not a dependency of the core domain.
- Model terminal business rejection separately from retryable delivery or transport failure.
- Treat market data streams as deltas that need snapshots for recovery.
- Keep position state separate from PnL or valuation formulas.
- Keep all examples synthetic and safe for public discussion.

## Core concepts

### Event

An event describes something that happened in the domain, such as a proposed order, a market price update, or a position change. Events are immutable inputs to risk evaluation.

### Policy

A policy evaluates one event and returns zero or more findings. Policies do not mutate shared state.

### Finding

A finding is an explainable risk signal. It includes the policy ID, severity, and a human-readable message.

### Decision

A decision summarizes the final engine action:

- `allow`: no findings require intervention
- `review`: one or more findings require human or asynchronous review
- `reject`: one or more findings are severe enough to block the event

Critical findings represent deterministic business rejections. Retrying the same
event without changing state should not make the decision pass.

## Current module boundaries

```text
cmd/riskctl      Demo CLI
internal/risk    Domain model, engine, and policies
docs             Public design notes and roadmap
```

## Event flow

```mermaid
flowchart LR
  MarketData["Market data"] --> Ingestion["Ingestion adapters"]
  Orders["Order events"] --> Ingestion
  Limits["Limit updates"] --> Ingestion
  Ingestion --> Journal["Append-only event journal"]
  Ingestion --> Engine["Risk engine"]
  Engine --> Decision["Risk decision"]
  Engine --> Snapshot["State snapshot"]
  Journal --> Replay["Deterministic replay"]
```

## Policy library shape

The policy library is intentionally small and composable. The public roadmap
covers:

- financial notional limits
- quantity limits
- exposure by account
- exposure by asset or asset group
- concentration thresholds
- price collars
- long and short position limits
- kill switches
- restricted instruments

## Future architecture

The core engine should remain independent from transport and storage choices. Planned adapters include:

- HTTP ingestion
- Kafka-compatible event ingestion
- durable event log
- real-time limit update stream
- state snapshots
- decision sink
- metrics and tracing
- benchmark suite
