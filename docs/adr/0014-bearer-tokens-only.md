# 0014 Bearer tokens only

- **Status:** Accepted (2026-11-30); supersedes the DPoP parts of [0005](0005-client-profiles.md), [0012](0012-secrets-for-servers-origins-for-browsers.md) and [0013](0013-applications-from-a-name-and-a-callback.md)
- **Date:** 2026-11-30

## Context

The server bound tokens to a client's key with DPoP (RFC 9449), and required
it of every SPA, every mobile app, and every service signing with its own
key. Each of them had to make a key, sign a proof for every token request
and every API call, and answer the server's nonce. No common sign-in library
for React Native or Expo makes proofs, so the mobile quickstarts shipped a
signing helper of their own, and an API built from the quickstarts had to
check proofs too.

DPoP is optional in OAuth: RFC 9700 recommends sender-constrained tokens, but
does not require them. The deployments this server is built for do not use
them, and the cost falls on every client and every API.

## Decision

**Every access token is a bearer token.** DPoP is removed: proofs, server
nonces, code binding (`dpop_jkt`), bound refresh tokens, the per-application
`dpop_bound_access_tokens` setting, the proof replay table and the discovery
entry.

- **A `DPoP` header is ignored.** A client still sending one gets a bearer
  token. `Authorization: DPoP …` is not a token: CSRF and the session read
  only `Bearer`, alike, so such a request is judged by its origin and
  cookie.
- **A token bound to a key, issued before this change, is refused** at
  every endpoint that reads tokens (`verifyAccessToken`), until it expires
  (an hour at most). Taking it as a bearer token would hand it to whoever
  copied it.
- **A client registering for bound tokens** (`dpop_bound_access_tokens`
  true, RFC 7591) is refused with `invalid_client_metadata`, never quietly
  given bearer tokens.
- **What protects tokens now:** PKCE (S256) on every code; refresh tokens
  rotated on each use, with a replayed one revoking its family; access
  tokens of an hour at most (fifteen minutes for a service), revocable at
  this server's endpoints; allowed origins for browser apps (ADR 0012).

**The upgrade (migration 00004)** ends what was bound to a key instead of
unbinding it: refresh tokens, unused codes and pending requests bound to a
key are deleted, and the people they belonged to sign in again. Then the
columns and the replay table are dropped. Going down restores the structure,
empty.

## Alternatives rejected

- **Keeping DPoP optional, off by default.** Every proof, nonce and binding
  path would stay, for a feature nothing here uses: the code and its tests
  are the cost, whoever turns it on.
- **Unbinding existing tokens in the migration.** A copied bound refresh
  token would become usable without its key: a silent downgrade of what was
  issued.
- **mTLS binding instead.** Refused for the reasons ADR 0006 gives.

## Consequences

- A stolen access token works for whoever holds it until it expires or is
  revoked; a stolen refresh token until its next use by either holder, when
  reuse detection ends the family. Browser and mobile apps keep tokens where
  scripts and other apps cannot read them: the quickstarts say how.
- **Breaking:** SPA and mobile apps that used DPoP get bearer tokens and
  must send `Authorization: Bearer`. Their users sign in once more after the
  upgrade. An API that required `Authorization: DPoP` must take Bearer.
- The SPA and mobile quickstarts no longer carry a proof helper; the mobile
  ones let their libraries exchange the code.
