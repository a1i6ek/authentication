# Go architecture

How the Go code is organised and why. For the API's shape see
[REST_API_GUIDE.md](REST_API_GUIDE.md); for day-to-day work see
[DEVELOPMENT_GUIDE.md](DEVELOPMENT_GUIDE.md). Decisions that predate this
document are in [../adr](../adr) — that folder is the history, and where this
document and an ADR disagree, the ADR's dates say which is newer.

## The shape in one paragraph

One binary (`cmd/vard`) builds a server in `internal/app`, the only package
that knows every other. The code under `internal/` is layered: `model` is the
vocabulary, `store` (with `database`, `cache`, `mail`, `passkey`, `signing`,
`outbound`) adapts the outside world, `authreq` → `signin` → `oauth` →
`oidc`/`federation` are the use cases, `httpapi` is the only HTTP surface,
and `crypto`, `brand`, `config` know nothing of the server. Each layer
imports only what is below it; `layers_test.go` at the repository root is the
rule that keeps it that way, so the dependency rule is enforced by `go test`,
not by review alone.

## Directory map

```
cmd/vard/        the binary: serve (default), migrate, admin create, keys reseal
internal/
  doc.go         the layer map, as package documentation
  model/         one file per table: types, validation, hashing, sealing; model.All()
  store/         every query and every transaction (the only writer)
  database/      the pool, migrations (setup + changelogs)
  cache/         Redis: shared limits, cached reads, session-DB handles
  mail/          templates and the sender
  passkey/       the WebAuthn relying party
  signing/       key loading, rotation, JWKS, token signing keys
  outbound/      the guarded HTTP client for federation calls
  authreq/       the authorization request every part shares; OAuth paths and errors
  signin/        password, passkey, OTP, email code, register, reset, sessions
  oauth/         authorize, token, refresh rotation, PAR, device, exchange, revoke,
                 introspect, register
  oidc/          discovery, userinfo, ID tokens, logout, back-channel
  federation/    social providers and enterprise SSO (OIDC and SAML)
  admin/         the panel's administrators: sign-in, MFA, passkeys
  httpapi/       server.go (the two route tables) and one package per subject
    <subject>/   handler.go, request.go, response.go, validation.go, types_test.go
    session/     who is calling: admin sessions, permissions, admin API tokens
    csrf/        JSON + Origin checks for cookie APIs
    middleware/  logging, recovery, security headers, CORS, body limit
    respond/     the problem-details catalogue (RFC 9457) and senders
    query/       bounded pagination/filter reads
    ratelimit/   per-address token bucket, Redis-backed when present
    validate/    shared field validation
  crypto/        jose (JWT, JWK, sealing), totp, recovery codes
  config/        the environment, validated
  brand/         the server's name and mark
  app/           the composition root (app.go, serve.go); apptest for tests
api/openapi/     the machine-readable API contract, bundled into the binary
i18n/            the English that ships
tests/integration/  the whole server over real HTTP (TestLive…)
examples/        five client applications
```

## Why it is not split further

- **`store` and `model` are deliberately whole** (ADR 0004). The store's
  cross-domain transactions — "whatever ends a user's access ends their
  tokens", "the first proof of an address ends what came before it" — are
  the security invariants, and they hold because only `store` can open a
  transaction or compose its private `…In(tx, …)` helpers. Splitting by
  domain would export those helpers and let any package choose which
  revocation to skip. `model` is the shared vocabulary; its types reference
  each other 149 times, and a split would put `Application` in one package
  and the `RefreshToken` that names it in another.
- **No repository interfaces.** A service calls the `*store.Store` it is
  given (constructor injection). The store is a concrete type; interfaces
  exist only at real boundaries (e.g. `cache.Cache`, `outbound` clients).
- **No use-case sub-packages.** `oauth` is one package with thirteen files,
  not thirteen packages; files inside a package are the grouping.
- **Gin, not net/http ServeMux.** The router was in place, is used
  extensively (170+ handler files), and provides nothing the standard
  library would need to replace; swapping it would be churn for ideology
  (see the brief's own rule: do not replace a working library without a
  concrete reason). Everything above routing — handlers, services, stores —
  is ordinary Go.
- **GORM stays.** It is the existing SQL strategy and it is effective; the
  store's transaction composition is built on it.

## The dependency flow

```
cmd → app → httpapi → oauth/oidc/federation/admin/signin → store, cache, …
                                            ↑                    ↑
                                      authreq, model        model, crypto, config
```

Rules, enforced by `layers_test.go`:

- `model` imports nothing of the server (only `crypto`, `brand`, `config`).
- `store` is the only package that writes queries; handlers never see SQL.
- Services never import `httpapi`; handlers never import `gin` inside a
  service. A service returns values and `authreq.Error`s; the handler
  translates.
- `oidc` and `federation` never import each other; both sit on `oauth`.
- Nothing outside `app` wires dependencies; nothing inside `app` answers an
  HTTP request.

## The composition root

`internal/app/app.go` is the one place that knows everything:

1. `config.Load` validates the environment (`VARD_*`).
2. `database.Connect` opens the pool; `cache.Open` Redis (optional — the
   server runs without it, and never falls back to insecure behaviour when
   it is configured but down).
3. `store.New(db).WithCache(shared)` makes the store.
4. `jose.NewSealer` loads the secret keys; `seed` writes the singleton rows.
5. `services.New` (in `httpapi/services`) builds the service provider —
   signing keys, then the use-case services.
6. `httpapi.New` builds the two gin engines, mounts every route, and puts
   both behind one handler.
7. `Run` serves it on one port and starts the background workers
   (key maintenance, audit sweeping, back-channel sender, metadata refresh),
   stopping everything in order within `shutdownGrace` (15 s) on signal.

`cmd/vard/main.go` only parses the sub-command and calls `app`.

## HTTP handlers

A handler package (`httpapi/<subject>`) is small and shaped the same way:

- `New(deps Deps) *Handler` — explicit dependencies, no globals.
- `handler.go` — one method per route: parse (`request.go`), validate
  (`validation.go`), call a service or the store, answer via `respond`.
- `response.go` — the answer shapes; `types_test.go` checks them against the
  OpenAPI schemas (`spec.Match`).

Handlers contain no business workflows, no token issuance, no authorization
decisions (those live in `httpapi/session` middleware and the services), and
no SQL.

## Errors

Two shapes, on purpose:

- REST APIs answer with **RFC 9457 problem details**
  (`application/problem+json`): `type` (a URL under the issuer naming the
  code), `title` (the status), `status`, `detail`, plus `code` and `params`
  extensions for translation. `respond.Define` registers each problem beside
  its handler; duplicates panic at startup.
- OAuth/OIDC endpoints answer with their specification's error format
  (RFC 6749 `error`/`error_description`, RFC 7662, and the OIDC error pages),
  because clients expect those.

Internal failures are logged with `respond.Failure` and answer `500 internal`
— SQL errors, paths and secrets never reach a client, and logs never hold
passwords, tokens or query strings.

## Testing layers

- **Unit** — table-driven tests next to the code; `httptest` for handlers;
  the store has real-database live tests.
- **Live** (`tests/integration`, `TestLive…`) — the whole server over HTTP
  against throwaway Postgres databases and Redis. `make test-integration`.
- **Contract** — `TestTheDescriptionHasEveryRouteAndNoOther` fails when a
  route exists without OpenAPI documentation or vice versa; `types_test.go`
  files hold every response shape to its schema.
- **Layers** — `layers_test.go` (see above).
- **Examples** — each example type-checks/builds (`make check-examples`) and
  `examples/check.sh` proves a real Vard token is accepted and everything
  else refused by every example API.
