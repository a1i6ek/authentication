# 0012 Secrets for servers, origins for browsers

- **Status:** Accepted (2026-11-28); the `machine` default changed by [0013](0013-applications-from-a-name-and-a-callback.md): a key, with a secret one choice away; DPoP removed by [0014](0014-bearer-tokens-only.md)
- **Date:** 2026-11-28
- **Supersedes:** the `machine` row of [0005](0005-client-profiles.md)

## Context

Connecting a service had become the hardest thing to do with this server.
ADR 0005 let a machine client authenticate with a signed assertion
(`private_key_jwt`) alone, with every token bound to a DPoP key. Both are
sound, but together they mean a JWT library, a key pair to keep, a proof on
every request and the server's nonce to answer before a service can make its
first call. Teams wiring up their own backends (an admin service, a payment
service) expect what every other provider and API gives them: an ID and a
secret, then a token.

Browsers had the opposite gap. The token endpoint and its siblings answer
every origin (`Access-Control-Allow-Origin: *`), and nothing tied a browser
app to the sites it runs on. PKCE and DPoP protect its tokens, but a client's
requests from any page on the web were taken.

## Decision

**A machine client authenticates with a client secret by default**
(`client_secret_basic`, or `client_secret_post`). It asks for a token with
`client_credentials` and one `resource`, and gets a bearer token of at most
fifteen minutes, with no refresh token: the RFC 6749 §4.4 flow every
provider offers. The secret is what every secret here is: 256 random bits,
kept as a hash, shown once, rotated with an overlap.

**Strict mode stays**: a machine client may use `private_key_jwt` instead,
and then its tokens are always bound to a DPoP key. One that names no method
but registers keys is in strict mode. `admin-cli` is made in strict mode, as
before. A machine client with a secret may still ask for DPoP-bound tokens.

**Every application has allowed origins**, the sites a browser may call the
provider's endpoints from for it, checked wherever a client authenticates
(token, PAR, revocation, introspection, device authorization):

| Profile      | Allowed origins                                                |
| ------------ | -------------------------------------------------------------- |
| `web`, `spa` | those listed; with none listed, its redirect URIs' origins     |
| `native`     | those listed (a web view's own scheme allowed); any, with none |
| `desktop`    | those listed; any, with none                                   |
| `machine`    | none: its credential never belongs in a browser                |

An origin is `scheme://host[:port]`: `https`, or `http` on loopback while
developed, no wildcard, no path. The check runs once the client has proved
itself, so a refusal tells nobody else anything about it. A request with no
`Origin` is not a browser's and is not asked about. The CORS answer stays
`*` without credentials: the decision is the token endpoint's, made per
client.

## Alternatives rejected

- **Static API keys sent on every call**, as a bot token is. Simpler still,
  but a key that never expires works for whoever holds it until someone
  notices, and every API must ask this server about every call instead of
  verifying a token itself.
- **Keeping `private_key_jwt` alone.** It is the stronger method, and stays
  one click away (the panel generates the key). As the only method it kept
  services from connecting at all, which is not secure either.
- **Answering CORS with the client's own origin.** The preflight happens
  before the client is known, so it cannot; refusing at the endpoint gives
  the same protection and a reason a developer can read.
- **No default origins.** Every browser app would break until someone listed
  its origins, though its redirect URIs already say where it runs.

## Consequences

- A service connects with three values: the token endpoint, its client ID,
  its secret. The console's Connect tab shows them, and a working request.
- A leaked machine secret is usable until it is rotated or the application
  is turned off; its tokens last fifteen minutes. Strict mode is there for
  the services that hold the most.
- A browser app on a site that is not its redirect URIs' origin needs that
  origin listed. Server-side code, which sends no `Origin`, is unchanged.
- Dynamic registration (RFC 7591) now registers a service with a secret,
  RFC 7591's default.
