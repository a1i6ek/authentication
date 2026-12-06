# 0022 The schema in Go, folded once more before release

- **Status:** Accepted (2026-12-05)

## Context

0021 squashed the schema into one setup whose DDL lives in `schema/up.sql`,
read through `embed`, and said the setup is never edited from then on. The
phone sign-in work that followed added five changelogs, versions 2 to 6, and
none of them has shipped: v0.0.1, the only tag, has the setup alone, and
nothing that must be kept runs on any of them.

## Decision

The five changelogs are folded back into the setup before they ship: version
1 makes the whole schema as the models describe it today — phone sign-in,
optional addresses and usernames included — and there are no changelogs
until the next change. The DDL moves from `schema/up.sql` into `schema.go`,
constants beside the code that runs them, so every migration file is Go. The
username backfill (migration 6) goes with the rest: a database the folded
setup builds has no rows to give names to.

0021 stands, with one change: what is never edited is `schema.go`.

A database that applied versions 2 to 6 names a version that is not here and
is refused, as 0021 arranged. One at v0.0.1's version 1 is told apart by
what the fold added — no `phone_settings` table — so `refuseSquashedHistory`
looks for that table whenever version 1 is applied, and refuses the database
without it.

## Alternatives rejected

Keeping the changelogs: five files of ALTERs to read, in order, to know the
schema, for a history no released database has.

The folded schema as a second version, so a v0.0.1 database is refused by
number: the setup is version 1 everywhere — code, tests, documents — and one
lookup of a table costs less than renumbering all of it.

## Consequences

- A database from any history before this one is refused
  (`ErrSquashedHistory`) and rebuilt; a development one with
  `make db-reset`. There is no step forward from v0.0.1's schema.
- `make migrate-new` writes version 2 as the next change, as before.
- An index the setup makes on an empty table needs no CONCURRENTLY; the rule
  for growing tables applies to changelogs again from version 2.
