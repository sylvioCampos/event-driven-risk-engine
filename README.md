# Event-Driven Risk Engine

An event-driven risk engine written in Go for evaluating financial domain events against composable risk policies.

This project is intentionally company-agnostic. It uses fictional examples, synthetic data, and generic architecture patterns so it can be discussed publicly as an open-source portfolio project.

## Why this project exists

Modern risk systems often need to react to streams of domain events: orders, position updates, market-data changes, settlements, and operational signals. This repository demonstrates how to build that kind of system with clear domain boundaries, testable policy logic, and production-minded engineering practices.

The goal is not to model any specific institution or trading venue. The goal is to show the engineering shape of a reliable risk service:

- event-first domain modeling
- deterministic policy evaluation
- explicit risk decisions
- observable and testable behavior
- CI/CD practices suitable for a public Go project

## Current status

The repository is at the foundation stage. It includes:

- a small policy engine
- example risk policies
- a CLI demo
- unit tests
- GitHub Actions CI
- public roadmap and contribution docs

## Quick start

```bash
go test ./...
go run ./cmd/riskctl
```

Example output:

```json
{
  "event_id": "evt-001",
  "action": "review",
  "findings": [
    {
      "policy_id": "max-notional",
      "severity": "medium",
      "message": "event notional 125000.00 exceeds limit 100000.00"
    }
  ]
}
```

## Architecture

The initial implementation focuses on a synchronous core that is easy to test. Future milestones will add asynchronous ingestion, durable event storage, observability, and benchmarked throughput.

```mermaid
flowchart LR
  Producer["Event producer"] --> Ingestion["Ingestion adapter"]
  Ingestion --> Engine["Risk engine"]
  Engine --> Policies["Policy set"]
  Engine --> Decision["Risk decision"]
  Decision --> Sink["Decision sink"]
```

See [docs/architecture.md](docs/architecture.md) and [docs/roadmap.md](docs/roadmap.md).

## Public safety

This repository must stay safe for public discussion:

- no private company names, internal project names, or proprietary system references
- no real customer, account, order, position, or market data
- no copied code from private repositories
- no credentials, endpoints, dashboards, screenshots, or operational details from private environments

## Development

```bash
make test
make lint
make run
```

The default tooling uses the Go standard toolchain. CI additionally runs formatting, vetting, tests with race detection, and vulnerability scanning.

## License

MIT. See [LICENSE](LICENSE).
