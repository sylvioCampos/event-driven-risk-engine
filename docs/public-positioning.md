# Public Positioning

This project is a public portfolio artifact. It should communicate risk-domain
engineering experience without revealing private rules, private infrastructure,
or company-specific behavior.

## What the project should demonstrate

- Event-driven architecture with clear boundaries.
- Pre-trade-style order evaluation.
- Financial and quantity limits.
- Exposure controls by account and asset.
- Concentration checks.
- Price collars.
- Long and short position limits.
- Kill switches and deterministic order rejection.
- Real-time limit updates.
- Event journals, replay, and snapshots.
- Observable Go services with CI/CD discipline.

## What the project must avoid

- Private company names, team names, project codenames, endpoints, credentials,
  screenshots, dashboards, runbooks, or values.
- Real client, account, order, market-data, or position records.
- Vendor-specific protocols unless they are represented through generic adapters
  and synthetic fixtures.
- Claims that cannot be validated from public code, tests, benchmarks, or docs.

## Transferable design principles

- A business rejection is terminal; a delivery failure may be retryable.
- Market data streams are deltas; snapshots are required for recovery.
- Positions are domain state; PnL is a separate calculation over that state.
- Durable queues are useful where losing work matters, but not every recurring
  or reactive task needs to become a persisted job.
- Replay only helps when event contracts, state versions, and policy versions are
  explicit.
