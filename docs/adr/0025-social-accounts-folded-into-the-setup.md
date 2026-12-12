# 0025 Social accounts without an address folded into the setup

- **Status:** Accepted (2026-12-12)

## Context

0023 left no changelogs. Two followed after v0.0.1, and neither shipped:
the panel's saved text moved from the app named `console` to `admin` (2),
and social providers that make accounts with neither an address nor a
number, Telegram among them, with linking by a verified number (3). A new
database has no `console` text to move, and nothing that must be kept runs
on either.

## Decision

They are folded into the setup as 0022 and 0023 did: version 1 makes the
schema as the models describe it today, with no `chk_users_contact`, the
`telegram` kind and `social_providers.link_verified_phones`, and there are
no changelogs until the next change.

0023 stands, with one change: what tells a version 1 from before a fold
apart is `social_providers.link_verified_phones`, which no earlier setup
has.

## Consequences

- A database that applied version 2 or 3, or whose version 1 has no
  `social_providers.link_verified_phones`, is refused (`ErrSquashedHistory`)
  and rebuilt; a development one with `make db-reset`, which drops its
  tables first.
- `make migrate-new` writes version 2 as the next change.
