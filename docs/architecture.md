# Architecture

Event-Driven Risk Engine is designed around explicit domain events and deterministic policy evaluation.

## Design goals

- Keep risk decisions explainable.
- Keep policy logic isolated and unit-testable.
- Prefer simple interfaces before adding infrastructure.
- Make asynchronous delivery an outer concern, not a dependency of the core domain.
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

## Current module boundaries

```text
cmd/riskctl      Demo CLI
internal/risk    Domain model, engine, and policies
docs             Public design notes and roadmap
```

## Future architecture

The core engine should remain independent from transport and storage choices. Planned adapters include:

- HTTP ingestion
- Kafka-compatible event ingestion
- durable event log
- decision sink
- metrics and tracing
- benchmark suite
