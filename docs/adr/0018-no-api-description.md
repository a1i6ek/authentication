# 0018 No API description

- **Status:** Accepted (2026-12-02); supersedes [0017](0017-json-description.md)
  and the OpenAPI description of [0011](0011-api-versioning.md). The versioning
  in 0011, its rules for what counts as breaking, and its problem details
  stand.

## Context

ADR 0011 made an OpenAPI description the source of truth, and ADR 0017 wrote
it as JSON, which `web/docs` showed. It was for clients of the API outside
this repository, and both apps' types were generated from it. The project is
becoming private, and the description will not be published. Keeping it meant
describing each endpoint a second time, a linter with its own packages, a type
generator in each app, and about ten thousand lines of generated types, of
which the apps used about fifteen hundred.

What it caught inside the project is still needed: a field renamed in the
server and not in an app only shows as something missing on a page.

## Decision

There is no OpenAPI description, and no `web/docs`. The server does not serve
`/api/v1/account/openapi.json` or `/api/v1/admin/openapi.json`.

Each app has the types it uses in `src/lib/api/types.ts`, written by hand.
`apitypes.Match` reads that file, and fails a test when an answer struct and
the type an app reads it with do not have the same fields.

0011 marks a deprecated spelling in the description. It is now marked where
its route is mounted, in `server.go`. The upgrade notes and the response
headers are as 0011 has them.

## Alternatives rejected

- **Keep the description, but do not serve it.** It would cost the same to
  maintain, and nobody outside would read it.
- **Write the types by hand, with no test.** Nothing would notice that the
  server and an app disagree.
- **Generate the types from the Go structs.** It needs another generator, and
  the structs do not say which values a string may have.

## Consequences

- A new endpoint has its types in one place, and nothing to generate.
- The tests compare the names of an object's own fields. They do not compare
  the fields' types, an object written inside another, or what is sent to the
  server. They cover the answers with an `apitypes.Match`, and answers no app
  reads are no longer checked.
- Removing the two paths is a breaking change by 0011's rules. It is made
  without a `/api/v2` because they described the API and were not part of
  what it does. Anyone who reads them has to stop.
- Nothing lists the API's endpoints for other people. The routes are in
  `internal/httpapi/server.go`.
