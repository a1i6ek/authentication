# 0020 Prometheus metrics, on a listener of their own

- **Status:** Accepted (2026-12-03)

## Context

Monitoring was once left to a separate project, so the server counted
nothing. Run in production, it needs to say how it is doing: how many
requests each route answers and how fast, how sign-ins and token requests
end, and how full its Postgres and Redis pools are.

## Decision

The server keeps Prometheus metrics (`prometheus/client_golang`) in
`internal/metrics` and serves them at `/metrics` on `VARD_METRICS_ADDR`, a
listener apart from the API's. Empty, nothing is served.

- Requests, by router, method, route pattern and status, with their
  latency. The route's pattern, never its path.
- Every activity log entry, by action, counted as GORM writes it: sign-ins,
  their failures and every administrator's change, from one place.
- Token requests by grant type and outcome; rate-limit refusals; cache hits
  and misses by group; mail and back-channel logout outcomes.
- The Postgres pool (`go_sql_*`), both Redis pools, the Go runtime and the
  process, and `build_info` with the version.

Labels hold only bounded values. A grant type the server does not know is
`other`, so a caller cannot add series.

## Consequences

- The port answers anybody who reaches it, like `VARD_ADDR`: it stays on
  loopback, or in compose on the internal `metrics` network, which a
  Prometheus joins from outside.
- No tracing and no OTLP: one dependency, nothing exported unless scraped.
