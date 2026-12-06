# 0023 The emailed-code sign-in folded into the setup

- **Status:** Accepted (2026-12-07)

## Context

0022 folded the phone changes into the setup and left no changelogs. Five
followed before anything shipped: the phone countries (2), the WhatsApp
webhook (3) and its template languages (4), sessions kept by the flow (5),
and the emailed code as a sign-in of its own (6). Nothing that must be kept
runs on any of them.

## Decision

They are folded into the setup as 0022 did: version 1 makes the schema as
the models describe it today, the default login flow comes from
`model.DefaultLoginFlow()` in the seed, and there are no changelogs until the
next change. `run`, the helper the changelogs shared, moves to
`changelogs.go` so the next one has it.

0022 stands, with one change: what tells a version 1 from before a fold
apart is `login_codes.email`, which no earlier setup has.

## Consequences

- A database that applied versions 2 to 6, or whose version 1 has no
  `login_codes.email`, is refused (`ErrSquashedHistory`) and rebuilt; a
  development one with `make db-reset`, which drops its tables first.
- `make migrate-new` writes version 2 as the next change.
