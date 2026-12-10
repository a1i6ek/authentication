# 0024 Hand-written API documentation

- **Status:** Accepted (2026-12-10); supersedes the "no `web/docs`" part of
  [0018](0018-no-api-description.md). Its decision against an OpenAPI
  description, and its hand-written types held by `apitypes.Match`, stand.

## Context

ADR 0018 removed the OpenAPI description and the `web/docs` that showed it.
People building on the server still need to know how to get a token, a
session, an account and roles, and what every endpoint takes and answers, in
English and in Russian. A generated reference says what a field is called; it
does not say which grant to use, why a refresh token was refused, or which
permission a call needs.

## Decision

`web/docs` is a SvelteKit app of hand-written articles, one Markdown file per
article in `src/content/<language>/`, in English and Russian, prerendered in
full: no server, no API calls, no OpenAPI. It uses the admin panel's design
tokens (`ads.css`).

It is held to the code by tests rather than generated from it:

- `TestEveryRouteIsDocumented` (`internal/http/docs_test.go`) fails when a
  route either router serves is not written as `` `METHOD /path` `` in every
  language's articles, or when an article names one no router serves.
- `content.spec.ts` fails when a language lacks an article another has, puts
  it elsewhere, or links to an article or heading that does not exist.

A change to a route, a body, a permission, a problem code or a rule people
rely on updates the articles in both languages in the same change.

## Consequences

- Every endpoint is described twice more (once per language). The tests catch
  a missing or stale path, never a stale sentence: reviewers read the
  articles with the code.
- The app is not in `docker-compose.yml`; its build is static files any
  server can serve.
