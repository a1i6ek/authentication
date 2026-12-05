# 0021 One schema for v0.0.1

- **Status:** Accepted (2026-12-03); the setup's file and the never-edited
  rule changed by 0022

## Context

Before v0.0.1 the schema was a setup and five changelogs, and a few names
disagreed with the rest: `mfa_factors` beside `user_factors`,
`admin_security` beside `mail_settings`, `audience` where the API says
`resource`, `tries` beside `attempts`, `remember` beside `remember_me`.
Nothing that must be kept runs on it.

## Decision

The history is squashed into one setup (version 1) whose `schema/up.sql` is
written by hand, grouped by what each table holds, every table after those
it refers to. The names are made to agree: `admin_factors`,
`admin_settings`, `resource`, `attempts`, `remember_me`. The setup seeds
English, Russian and Kyrgyz itself (ADR 0019's migration 6 is folded in).

Liquibase was considered and not taken: it needs a JVM beside a Go binary
that migrates itself, and every test and `make db-reset` would need it too.
goose stays, recording versions in `schema_migrations` instead of
`goose_db_version`, so a database made before v0.0.1 is told apart and
refused (`ErrSquashedHistory`) rather than half-migrated.

## Consequences

- Every database made before v0.0.1 is rebuilt; nothing is carried over.
- From here on the setup is never edited: a change is a changelog.
