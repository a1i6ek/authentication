# 0017 The API description in JSON pieces

- **Status:** Superseded by [0018](0018-no-api-description.md). Accepted
  (2026-12-01); replaced the YAML files of [0011](0011-api-versioning.md).

## Context

The description was YAML files that referred to each other. A root file
listed every path a second time, as a reference such as
`./admin/users.yaml#/~1api~1v1~1admin~1users~1{id}`, so each new endpoint was
two edits. Putting it together took a resolver that rewrote references
between files, and the server imported a YAML parser for it. Eighteen schemas
were written out in both APIs. Most summaries repeated the path ("Read
users/{id}"), and there were no examples.

## Decision

Every file is JSON, and a piece of an OpenAPI document. An API's description
is its pieces merged: `common.json` and every file in the API's folder.

- `api.json` has its title, introduction and tags, in the order they are
  shown.
- `components.json` has its schemas. What both APIs share is in
  `common.json`.
- Every other file has the paths of one tag.

References are the merged document's own (`#/components/schemas/User`).
Saying the same thing in two files is an error. Tests check that every
reference is to something, and that every tag is listed and used.

A summary says what the endpoint does ("Create a user"), and a description
what its handler does that the summary does not say. Fields have `examples`
where the value is not obvious.

## Alternatives rejected

- **The same files, as JSON.** It would keep the repeated path list and the
  resolver.
- **One file for each API.** The admin API's would be thousands of lines, and
  most changes would touch it.
- **Generating it from the Go code.** The description is what the code is
  checked against (0011).

## Consequences

- A new endpoint is one edit in one file.
- JSON has no comments. What they said is in descriptions, which readers see.
- An editor cannot follow a reference into another file. The tests catch one
  that is wrong.
- Paths, schemas, operation IDs and status codes did not change.
