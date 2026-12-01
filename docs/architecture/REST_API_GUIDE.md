# REST API guide

The shape of Vard's HTTP APIs: the two routers, the resource layout, the
conventions every endpoint follows, and how the server and the apps are kept
in step.

## One port, two routers

The binary listens once, on `VARD_ADDR` (`127.0.0.1:8080` by default), and
`httpapi.New` picks a router by path (ADR 0016):

| Router | Paths             | Serves                                                                         |
| ------ | ----------------- | ------------------------------------------------------------------------------ |
| admin  | `/api/v1/admin/…` | the console's admin API                                                        |
| public | everything else   | OAuth 2.0 / OpenID Connect protocol endpoints, the account API, health checks |

A path exists on exactly one of them — that is decided only in
`internal/httpapi/server.go` (`registerPublicRoutes`, `registerAdminRoutes`),
nowhere else. Each router has its own cookies, CSRF origin, HSTS and rate
limits. The port is plain HTTP behind the web apps, which proxy it so the
browser talks to one origin per app; it is never published.

## Protocol endpoints are not REST

OAuth and OIDC endpoints keep their specification-defined paths, methods and
request/response formats — they are protocol operations, not resources:

```
GET  /.well-known/openid-configuration   discovery
GET  /oauth2/authorize                    authorization code flow (PKCE S256 for every client)
POST /oauth2/token                        code, refresh, device, client_credentials, token exchange
POST /oauth2/par                          pushed authorization requests (RFC 9126)
POST /oauth2/device_authorization         device flow (RFC 8628)
POST /oauth2/register                     dynamic client registration (RFC 7591)
GET  /oauth2/userinfo                     OIDC UserInfo
GET/POST /oauth2/logout                   RP-initiated logout
POST /oauth2/revoke                       revocation (RFC 7009)
POST /oauth2/introspect                   introspection (RFC 7662; RFC 9701 JWT answers)
GET  /oauth2/jwks                         signing keys
```

These answer with their specs' error formats, not problem details.

## The REST APIs

Everything else is resource-oriented. Nouns, collections, standard methods:

```
GET    /api/v1/admin/users                 list (paginated, filterable)
POST   /api/v1/admin/users                 create
GET    /api/v1/admin/users/{id}            one
PATCH  /api/v1/admin/users/{id}            partial update
DELETE /api/v1/admin/users/{id}            delete
```

The same shape holds for `applications`, `apis`, `user-roles`, `sso-connections`,
`social-providers`, `login-flows`, `languages`, `admin-roles`, and the account
API (`/api/v1/account/…`: `me`, `sessions`, `consent`, `two-step`, …).
Sub-resources are nested under their owner (`/applications/{id}/apis`,
`/users/{id}/role-mappings`).

### Conventions

- **Status codes** say what happened: `200`/`201`/`204` on success,
  `400` invalid input, `401` not signed in, `403` signed in but not allowed,
  `404` unknown (or hidden), `409` a unique value taken, `415` a non-JSON
  body to a cookie API, `429` rate limited, `500` anything internal.
  A failure is never `200`.
- **Bodies** are JSON, encoded the same way everywhere; files (logos,
  language exports) are the exception.
- **Problem details** (RFC 9457) for every non-OAuth error:
  `application/problem+json` with `type`, `title`, `status`, `detail`, plus
  `code` and `params` the apps translate. Problem `type`s are stable URLs of
  the form `<issuer>/problems/<code>`, each with its sentence in
  `i18n/<app>/server.en.json`.
- **Versioning**: `/api/v1` today; a breaking change is a new version, not a
  silent reshape (ADR 0011).

### Authentication and authorization

- The **account API** takes the user's `__Host-` session cookie (HttpOnly,
  SameSite=Lax; Secure over https), read only through `session.Token` — a
  duplicated cookie is none.
- The **admin API** takes the administrator's session cookie, or an admin API
  access token (`Authorization: Bearer`), whose scopes stand in for roles.
- Authentication establishes who is calling; **authorization is a separate
  check** — `session.Can`, `session.CanAnywhere`, `session.RequireSuperAdmin`
  per route group in `server.go`, and handlers narrow again where a route
  spans applications.
- CSRF: cookie APIs take state changes only as `application/json` from the
  app's own origin (`csrf.New`). Token endpoints carry no victim's cookie and
  are judged by the client's credentials (ADR 0012: secrets for servers,
  origins for browsers).
- Rate limiting is per address and Redis-shared; the token endpoints get
  their own looser bucket (`httpapi.TokenLimitMultiple`).

## Pagination, filtering, sorting

Collection endpoints paginate with bounded offsets today (`offset`, `limit`
capped by `query.MaxOffset` and a per-endpoint page cap). Ordering is
deterministic (a unique tiebreaker). Filters and sort fields are **allowlists validated in
`validation.go`** — user input never becomes a SQL identifier or expression.

## The contract, and keeping it honest

- Each app's types are in its `src/lib/api/types.ts`, written by hand
  (ADR 0017).
- `types_test.go` (`apitypes.Match`) holds an answer struct to the type an app
  reads it with: both have the same fields, or the test fails. It compares
  the names of an object's own fields, not their types.
- `TestEveryRouteIsReachableThroughItsApp` fails if no app passes a route on.
- `TestErrorCodesMatchTheCatalogs` holds the problem codes to the sentences
  in `i18n/`.

## Health

- `GET /healthz` — the process is up.
- `GET /readyz` — the database answers (2 s cap); `503` otherwise.

Neither reveals dependency internals beyond that.

## CORS

The provider endpoints (`/oauth2/…`, `/.well-known/…`) carry an open CORS
policy without credentials; the cookie APIs do not answer cross-origin
browsers at all (their SameSite cookies and the CSRF origin check are the
boundary). Redirects carry no `Referer` (`Referrer-Policy: no-referrer`), so
codes and state are not leaked onward.
