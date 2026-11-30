# Development guide

How to run Vard, and where each kind of change goes. Read
[GO_ARCHITECTURE.md](GO_ARCHITECTURE.md) first for the shape; this guide is
the day-to-day part.

## Running it

Prereqs: Go (see `go.mod`), Postgres, Redis (optional), Node, Bun (the two
web apps), Java 25 + Maven Wrapper for the Spring example.

```sh
cp .env.example .env          # fill in the database DSN and a VARD_SECRET_KEY
make migrate-up               # schema
make dev                      # API on :8080/:8081, apps on http://localhost:5173 and :5174
```

`scripts/start.sh` overrides the issuer and app URLs to the local addresses
and trusts only the local proxies, whatever `.env` says. Production builds:
`make start` (builds the binary and both apps). The whole check suite:
`make ci` (= `check` + live integration tests + config + vulnerability
scans). `make check` alone is lint + unit tests and is the bar every change
must clear.

First administrator: `cmd/vard admin create -email … -first-name …` (password
on stdin), or the setup page on a fresh database. Secrets:
`scripts/db.sh`, `scripts/vuln.sh`; migrations: `make migrate-new name=x`.

## Where does a change go?

| I want to…                                   | Where |
| -------------------------------------------- | ----- |
| add a REST endpoint                          | a method on the subject's handler in `internal/httpapi/<subject>`; mount it in `internal/httpapi/server.go` behind its session/permission middleware; describe it in `api/openapi/<account|admin>/<tag>.yaml` in the same commit |
| add business logic                           | the service package (`internal/oauth`, `internal/signin`, …) — never in the handler; return values or `authreq.Error`, never HTTP |
| add a SQL query                              | `internal/store` (one file per subject); a new cross-domain invariant is a new `…In(tx, …)` composition inside the store |
| validate permissions                         | the route group in `server.go` (`session.Can`, `session.CanAnywhere`, `session.RequireSuperAdmin`); handlers narrow with `session.Allowed`/`Reach` when a route spans applications |
| add an error answer                          | `respond.Define(status, "code", respond.Admin|Public|Both)` beside the handler (or `respond/shared.go`); add the code to `common.yaml`'s `ProblemCode`, the sentence as `error.<code>` in `i18n/<app>/server.en.json`; OAuth endpoints extend `authreq`'s error catalogue instead |
| add a model type                             | its own file in `internal/model`, embedding `Base`, registered in `model.All()` (bump `TestAllListsEveryModel`); sealed columns get a `…Where` in `model/sealed.go` and join `store.SealedColumns` |
| add a migration                              | `make migrate-new name=x` (a changelog under `internal/database/migrations/changelogs`); never edit `migrations/setup` once released; an index on a growing table is `CONCURRENTLY` via `addOutsideTransaction`; a `down` is required |
| add middleware                               | `internal/httpapi/middleware` for the shared chain; per-route guards belong in `internal/httpapi/session` — and only if they aren't better done in the handler |
| add OAuth functionality                      | the protocol package (`internal/oauth`, `internal/oidc`); wire the service in `internal/httpapi/services`; endpoints keep their spec paths in `server.go` |
| add an example feature                       | the example's own directory — each is a standalone project |

`internal/httpapi/fields` is the smallest complete handler package to copy.

## Rules that keep the system honest

- `layers_test.go` enforces the import layers; a new folder goes in its
  `layerOf` map.
- `store` writes every query; `httpapi` answers every request; rules live in
  `validation.go` and `model`. No repository interfaces.
- Anything handed out (codes, tokens, sessions) is 256 random bits stored as
  SHA-256; single use is one conditional UPDATE. The security invariants in
  [CLAUDE.md](../../CLAUDE.md) are not style — keep each one and add a test
  for every new case.
- Nothing internal reaches a browser: defined problems or a logged `500`.

## Testing

```sh
make test          # unit tests
make test-integration   # TestLive… over throwaway Postgres (and Redis if set)
make check-examples    # build/type-check the five examples
```

- Unit tests are table-driven and live beside the code; HTTP handlers use
  `httptest`; the store's live tests run against a real database.
- A live test (`TestLive…`) exercises the whole server over HTTP. The
  throwaway databases are created from the DSN in `.env`
  (`VARD_TEST_DB_DSN` overrides); point `VARD_TEST_REDIS` at Redis for the
  cache-behaviour tests.
- Regression tests for a security fix are mandatory and go in the same commit
  (see `tests/integration` for the live ones, `internal/*/…_test.go` for
  unit ones).
- Run the race detector when touching concurrency: `go test -race ./…`.

## End-to-end example check

With the stack up (`make dev`) and an administrator:

```sh
cd examples
ADMIN_URL=http://localhost:5174 ISSUER=http://localhost:5173 \
  ADMIN_EMAIL=you@example.com ADMIN_PASSWORD=… ./register.sh
# start the go-app, spring-app, sveltekit-app (README.md in each)
ADMIN_URL=… ISSUER=… ADMIN_EMAIL=… ADMIN_PASSWORD=… ./check.sh
```

`register.sh` creates the applications, the Orders API and a demo user, and
writes each app's `.env` (never committed). `check.sh` asks Vard for machine
tokens and asserts every example API takes a scoped Vard token and refuses a
missing, forged, wrong-audience or wrong-scheme one. The Flutter and Expo
apps call the go-app's API from a device; there is no emulator step in CI.

## Common commands

| What | Command |
| ---- | ------- |
| format | `make fmt` |
| lint + unit tests | `make check` |
| everything CI does | `make ci` |
| API types for the apps | `make generate` |
| migration | `make migrate-new name=x`, `migrate-up`, `migrate-down`, `db-reset` |
| example apps | `make check-examples` |
| rename the project | `make rename name="New Name" slug=newslug` |

## Troubleshooting

- **`migrate` refuses an old database**: the history was squashed
  (2026-11-26); a database older than the squash is refused — take a dump and
  start from the setup schema, or restore into a fresh one.
- **The apps say the API is unreachable**: `make dev` must own the addresses;
  check `.logs/` for the API and each app.
- **`test-integration` finds no database**: set `VARD_DB_DSN` in `.env` or
  `VARD_TEST_DB_DSN` for a throwaway target.
