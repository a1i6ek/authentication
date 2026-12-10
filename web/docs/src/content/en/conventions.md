---
title: Requests, errors and limits
description: How every endpoint takes a request and answers: bodies, status codes, problem details, paging, rate limits and versions.
section: start
order: 2
icon: ri-list-check-2
---

## Requests

- **Bodies are JSON.** The account and admin APIs take a state change (`POST`, `PUT`, `PATCH`, `DELETE` with a body) only as `Content-Type: application/json`; anything else answers `415 unsupported_body`. The exceptions are files: a logo is uploaded as its own bytes.
- **The provider takes forms.** `/oauth2/token`, `/oauth2/par`, `/oauth2/revoke`, `/oauth2/introspect` and `/oauth2/device_authorization` take `application/x-www-form-urlencoded`, as OAuth 2.0 says. `/oauth2/register` takes JSON.
- **Cookies or a token.** A cookie API judges a request by its session cookie, or by `Authorization: Bearer <token>` when one is sent. Only the `Bearer` scheme counts.
- **Changes come from the app's own origin.** A cookie request that carries an `Origin` header must carry the app's own (the sign-in app's for the account API, the admin panel's for the admin API), or it answers `403 cross_origin`. A request without `Origin` (a script, `curl`) or with a bearer token is not held to this.

## Status codes

| Status              | Means                                                                  |
| ------------------- | ---------------------------------------------------------------------- |
| `200`, `201`, `204` | Done. `201` made something; `204` has no body.                         |
| `400`               | The request is invalid: a field is missing, too long, or breaks a rule |
| `401`               | Not signed in, or the token is refused                                 |
| `403`               | Signed in, but not allowed: a permission or scope is missing           |
| `404`               | No such thing, or one you may not see                                  |
| `409`               | A unique value is taken (an address, a name)                           |
| `415`               | A body that is not JSON                                                |
| `429`               | Too many requests: wait `Retry-After` seconds                          |
| `500`               | Something failed inside. Nothing internal is said; it is logged        |

A failure is never a `200`.

## Problem details

The account and admin APIs answer every failure with a problem details object (RFC 9457), `Content-Type: application/problem+json`:

```json
{
	"type": "https://id.example.com/problems/user_not_found",
	"title": "Not Found",
	"status": 404,
	"detail": "There is no such user.",
	"code": "user_not_found"
}
```

| Member   | What                                                                     |
| -------- | ------------------------------------------------------------------------ |
| `type`   | A stable URL naming the problem: the issuer, `/problems/`, and its code  |
| `title`  | The status's own name                                                    |
| `status` | The status code                                                          |
| `detail` | A sentence in English, for a person                                      |
| `code`   | The problem's code. **Branch on this**, never on `detail`                |
| `params` | Values the sentence names, such as `{"field": "email"}`, when it has any |

Common codes:

| Code               | Status | When                                                       |
| ------------------ | ------ | ---------------------------------------------------------- |
| `invalid_body`     | 400    | The body is not the JSON the endpoint takes                |
| `not_signed_in`    | 401    | No session, or it has ended                                |
| `token_refused`    | 401    | An admin API token that is invalid, expired or not allowed |
| `forbidden`        | 403    | The caller lacks the permission the endpoint needs         |
| `cross_origin`     | 403    | A cookie request from another origin                       |
| `unsupported_body` | 415    | A change sent as anything but JSON                         |
| `rate_limited`     | 429    | Too many requests from this address                        |

### OAuth errors

The provider's endpoints answer as OAuth 2.0 does (RFC 6749), not with problem details:

```json
{ "error": "invalid_grant", "error_description": "the code has expired" }
```

`error` is one of RFC 6749's codes (`invalid_request`, `invalid_client`, `invalid_grant`, `unauthorized_client`, `unsupported_grant_type`, `invalid_scope`), RFC 8707's `invalid_target`, or RFC 8628's `authorization_pending` and `slow_down`. A bearer token refused at `/oauth2/userinfo` is said in `WWW-Authenticate`.

## Paging and filtering

Lists take `limit` and `offset` and answer with the page and how many there are in all:

```bash
curl -s "https://admin.example.com/api/v1/admin/users?limit=50&offset=100&search=ada" \
  -H "Authorization: Bearer $TOKEN"
```

```json
{ "users": [ … ], "total": 1342, "limit": 50, "offset": 100 }
```

`limit` defaults to 50 and is capped per endpoint (200 for users, 500 for applications and roles). The order is fixed, so paging never skips or repeats. Filters are named per endpoint (`search`, `verified`, `role`, `default`); an unknown one is ignored.

## Rate limits

Every address has a budget per minute, shared between the server's replicas. Over it, an endpoint answers `429` with `Retry-After`. The token endpoints (`/oauth2/token`, `/oauth2/authorize`, `/oauth2/par`, revocation, introspection, device and registration) have a budget ten times larger, because one backend may refresh tokens for many people.

Signing in is throttled on its own, by network and by the address typed, and never locks an account: a wrong password costs a try, and a browser the person has used before keeps its own budget.

## Versions

Every path is under `/api/v1`. A change that could break a caller — a field removed or renamed, a meaning changed — comes as `/api/v2`, not in place. Adding a field to an answer, or an optional field to a request, is not breaking: ignore fields you do not know.

## Health

The server's own port answers two checks, for an orchestrator. They are not passed on by either app.

| Endpoint       | Answers                                                                             |
| -------------- | ----------------------------------------------------------------------------------- |
| `GET /healthz` | `200 {"status":"ok"}` while the process is up                                       |
| `GET /readyz`  | `200 {"status":"ready"}` when the database answers within 2 s, else `503 not_ready` |
